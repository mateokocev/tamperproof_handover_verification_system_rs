import { useCallback, useEffect, useState, type ComponentProps } from "react"
import type { Address, Hex } from "viem"
import { api, type Party, type Shipment, type StatusEvent } from "@/lib/api"
import { findWallet } from "@/lib/wallets"
import {
  signEvent,
  payloadHash,
  ZERO_HASH,
  ZERO_ADDRESS,
  type EventMessage,
} from "@/lib/signing"
import { short } from "@/lib/format"
import { friendlyError, partyName } from "@/lib/names"
import { useBusy } from "@/lib/useBusy"
import { cn } from "@/lib/utils"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { toast } from "sonner"
import { PageHeader, Field, Mono } from "@/components/common"

const STEPS = ["RECEIVED", "PREPARED", "PICKED_UP", "IN_TRANSIT", "DELIVERED"]

const RANK: Record<string, number> = {
  CREATED: 0,
  RECEIVED: 1,
  PREPARED: 2,
  PICKED_UP: 3,
  IN_TRANSIT: 4,
  DELIVERED: 5,
}

const RECEIVER_ROLE: Record<string, string> = {
  PICKED_UP: "COURIER",
  IN_TRANSIT: "COURIER",
  DELIVERED: "ORDERING_BODY",
}

function allowedSteps(current: string) {
  if (current === "DELIVERED") return []
  return STEPS.filter((s) => RANK[s] >= (RANK[current] ?? 0))
}

function nextStep(current: string) {
  const steps = allowedSteps(current)
  return steps.find((s) => RANK[s] > (RANK[current] ?? 0)) ?? steps[0] ?? ""
}

function PartySelect({
  parties,
  value,
  onChange,
  by,
  needsKey = false,
  ...rest
}: {
  parties: Party[]
  value: string
  onChange: (v: string) => void
  by: "id" | "wallet_address"
  needsKey?: boolean
} & Omit<ComponentProps<"select">, "value" | "onChange">) {
  return (
    <select
      {...rest}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="h-9 w-full rounded-md border bg-transparent px-2 text-sm"
    >
      <option value="">—</option>
      {parties.map((p) => {
        const missingKey = needsKey && !findWallet(p.wallet_address)
        return (
          <option key={p.id} value={p[by]} disabled={missingKey}>
            {p.legal_name} ({short(p.wallet_address, 4)}){missingKey ? " · no key" : ""}
          </option>
        )
      })}
    </select>
  )
}

export function Shipments() {
  const [parties, setParties] = useState<Party[]>([])
  const [shipments, setShipments] = useState<Shipment[]>([])
  const [selected, setSelected] = useState<Shipment | null>(null)
  const [events, setEvents] = useState<StatusEvent[]>([])

  const [orderRef, setOrderRef] = useState("")
  const [ordererId, setOrdererId] = useState("")
  const [providerAddr, setProviderAddr] = useState("")

  const [status, setStatus] = useState("RECEIVED")
  const [toAddr, setToAddr] = useState("")
  const [weight, setWeight] = useState("1000")
  const [temperature, setTemperature] = useState("4")
  const [location, setLocation] = useState("")
  const [note, setNote] = useState("")

  const createAction = useBusy()
  const appendAction = useBusy()

  const refreshShipments = useCallback(async () => {
    try {
      setShipments(await api.listShipments())
    } catch (e) {
      toast.error((e as Error).message)
    }
  }, [])

  useEffect(() => {
    api.listParties().then(setParties).catch((e) => toast.error((e as Error).message))
    refreshShipments()
  }, [refreshShipments])

  const select = useCallback(async (s: Shipment) => {
    setSelected(s)
    setStatus(nextStep(s.current_status))
    setToAddr("")
    try {
      setEvents(await api.listEvents(s.id))
    } catch (e) {
      toast.error((e as Error).message)
    }
  }, [])

  const name = (address?: string | null) => partyName(parties, address)

  function createShipment() {
    return createAction.run(async () => {
      if (!orderRef.trim() || !ordererId || !providerAddr) {
        toast.error("Enter an order ref and pick both the orderer and the provider.")
        return
      }
      const provider = parties.find((p) => p.wallet_address === providerAddr)
      try {
        const s = await api.createShipment({
          order_ref: orderRef.trim(),
          orderer_party_id: ordererId,
          provider_party_id: provider?.id ?? "",
          current_custodian: providerAddr,
        })
        toast.success(`shipment ${s.order_ref} created`)
        setOrderRef("")
        await refreshShipments()
        await select(s)
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  function appendEvent() {
    return appendAction.run(async () => {
      if (!selected) return
      if (!toAddr) {
        toast.error("Pick who receives the package first.")
        return
      }
      const from = (selected.current_custodian || ZERO_ADDRESS) as Address
      const to = toAddr as Address
      const toWallet = findWallet(to)
      if (!toWallet) {
        toast.error("The receiver's key is not in this browser. Register that party here in Registry first.")
        return
      }
      const prevEventHash = (selected.last_event_hash || ZERO_HASH) as Hex
      const sequenceNo = BigInt(events.length)
      const emittedAt = BigInt(Math.floor(Date.now() / 1000))
      const payload = {
        temperature_c: Number(temperature || "0"),
        location: location.trim(),
        note: note.trim(),
      }
      const payloadStr = JSON.stringify(payload)
      const message: EventMessage = {
        orderId: selected.order_ref,
        sequenceNo,
        prevEventHash,
        status,
        from,
        to,
        weightGrams: BigInt(weight || "0"),
        payloadHash: payloadHash(payloadStr),
        emittedAt,
      }
      try {
        const sigTo: Hex = await signEvent(toWallet.privateKey, message)
        const fromWallet = findWallet(from)
        const sigFrom = fromWallet ? await signEvent(fromWallet.privateKey, message) : ""
        await api.appendEvent(selected.id, {
          status,
          from_address: selected.current_custodian || "",
          to_address: to,
          weight_grams: Number(weight || "0"),
          sequence_no: Number(sequenceNo),
          prev_event_hash: prevEventHash,
          payload,
          emitted_at: Number(emittedAt),
          sig_to: sigTo,
          sig_from: sigFrom,
        })
        toast.success(`${status}: ${name(from)} → ${name(to)}, signed by both and appended`)
        await refreshShipments()
        const updated = (await api.listShipments()).find((x) => x.id === selected.id)
        if (updated) await select(updated)
      } catch (e) {
        toast.error(friendlyError(e, parties))
        if (e instanceof Error && e.message.includes("chain state")) {
          await refreshShipments()
          const latest = (await api.listShipments()).find((x) => x.id === selected.id)
          if (latest) await select(latest)
        }
      }
    })
  }

  const requiredRole = RECEIVER_ROLE[status]
  const receivers = requiredRole
    ? parties.filter((p) => p.role_descriptor === requiredRole)
    : parties
  const steps = selected ? allowedSteps(selected.current_status) : []

  return (
    <div className="space-y-6 p-6">
      <PageHeader title="OMS" subtitle="Shipments & the append-only, signed custody chain" />
      <div className="grid gap-6 lg:grid-cols-[20rem_1fr]">
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">New shipment</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <Field label="Order ref">
                <Input
                  value={orderRef}
                  onChange={(e) => setOrderRef(e.target.value)}
                  placeholder="e.g. ORD-001"
                  spellCheck={false}
                />
              </Field>
              <Field label="Orderer (buyer)">
                <PartySelect
                  parties={parties.filter((p) => p.role_descriptor === "ORDERING_BODY")}
                  value={ordererId}
                  onChange={setOrdererId}
                  by="id"
                />
              </Field>
              <Field label="Provider (seller — first custodian)">
                <PartySelect
                  parties={parties.filter((p) => p.role_descriptor === "SALE_BODY")}
                  value={providerAddr}
                  onChange={setProviderAddr}
                  by="wallet_address"
                />
              </Field>
              <Button className="w-full" onClick={createShipment} disabled={createAction.busy}>
                {createAction.busy ? "Creating…" : "Create shipment"}
              </Button>
              <p className="text-xs text-muted-foreground">
                Normally shipments are opened by placing an order in the Webshop.
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-sm">Shipments · {shipments.length}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-1">
              {shipments.map((s) => (
                <button
                  key={s.id}
                  onClick={() => select(s)}
                  className={cn(
                    "w-full rounded border px-3 py-2 text-left text-xs transition-colors",
                    selected?.id === s.id ? "bg-accent" : "hover:bg-accent/50",
                  )}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-medium">{s.order_ref}</span>
                    <Badge variant="outline" className="text-xs">
                      {s.current_status}
                    </Badge>
                  </div>
                  <div className="mt-0.5 truncate text-muted-foreground">
                    held by {name(s.current_custodian)}
                  </div>
                </button>
              ))}
              {shipments.length === 0 && (
                <div className="py-6 text-center text-xs text-muted-foreground">none yet</div>
              )}
            </CardContent>
          </Card>
        </div>

        <div className="space-y-6">
          {!selected && (
            <Card>
              <CardContent className="py-16 text-center text-sm text-muted-foreground">
                Select or create a shipment
              </CardContent>
            </Card>
          )}
          {selected && (
            <>
              <Card>
                <CardHeader>
                  <CardTitle className="text-sm">
                    Append signed event · {selected.order_ref}
                  </CardTitle>
                </CardHeader>
                {steps.length === 0 ? (
                  <CardContent className="py-6 text-center text-sm text-muted-foreground">
                    Delivered — the custody chain is closed. Check it in Audit Chain.
                  </CardContent>
                ) : (
                  <CardContent className="grid gap-3 sm:grid-cols-4">
                    <Field label="Status">
                      <select
                        value={status}
                        onChange={(e) => {
                          setStatus(e.target.value)
                          setToAddr("")
                        }}
                        className="h-9 w-full rounded-md border bg-transparent px-2 text-sm"
                      >
                        {steps.map((s) => (
                          <option key={s} value={s}>
                            {s}
                          </option>
                        ))}
                      </select>
                    </Field>
                    <Field label={`Receiver${requiredRole ? ` (${requiredRole})` : ""}`}>
                      <PartySelect
                        parties={receivers}
                        value={toAddr}
                        onChange={setToAddr}
                        by="wallet_address"
                        needsKey
                      />
                    </Field>
                    <Field label="Weight (g)">
                      <Input
                        value={weight}
                        onChange={(e) => setWeight(e.target.value)}
                        inputMode="numeric"
                      />
                    </Field>
                    <Field label="Temp (°C)">
                      <Input
                        value={temperature}
                        onChange={(e) => setTemperature(e.target.value)}
                        inputMode="decimal"
                      />
                    </Field>
                    <Field label="Location">
                      <Input value={location} onChange={(e) => setLocation(e.target.value)} placeholder="e.g. Zagreb DC" />
                    </Field>
                    <Field label="Note">
                      <Input value={note} onChange={(e) => setNote(e.target.value)} placeholder="e.g. seal intact" />
                    </Field>
                    <div className="flex items-end">
                      <Button className="w-full" onClick={appendEvent} disabled={appendAction.busy}>
                        {appendAction.busy ? "Signing…" : "Sign & append"}
                      </Button>
                    </div>
                    <p className="text-xs text-muted-foreground sm:col-span-4">
                      The current holder ({name(selected.current_custodian)}) and the receiver both
                      sign this handover with their own wallet. OMS only accepts it if both signatures
                      match, both parties are ACTIVE, the status moves forward, and PICKED_UP /
                      IN_TRANSIT go to a courier while DELIVERED goes to the buyer.
                    </p>
                  </CardContent>
                )}
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle className="text-sm">
                    Custody chain · {events.length} events
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="w-8">#</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>From → To</TableHead>
                        <TableHead>Wt</TableHead>
                        <TableHead>Prev hash</TableHead>
                        <TableHead>Hash</TableHead>
                        <TableHead>Sig</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {events.map((e) => (
                        <TableRow key={e.id}>
                          <TableCell className="tabular-nums">{e.sequence_no}</TableCell>
                          <TableCell>
                            <Badge variant="outline" className="text-xs">
                              {e.status}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-xs">
                            {name(e.from_address)} → {name(e.to_address)}
                          </TableCell>
                          <TableCell className="tabular-nums text-xs">{e.weight_grams}</TableCell>
                          <TableCell>
                            <Mono className="text-muted-foreground">
                              {e.prev_event_hash && e.prev_event_hash !== ZERO_HASH
                                ? short(String(e.prev_event_hash), 4)
                                : "genesis"}
                            </Mono>
                          </TableCell>
                          <TableCell>
                            <Mono>{short(String(e.event_hash), 4)}</Mono>
                          </TableCell>
                          <TableCell>
                            {e.sig_to ? (
                              <Badge
                                variant="outline"
                                className="border-emerald-500/30 text-xs text-emerald-400"
                              >
                                {e.sig_from ? "2 signatures" : "signed"}
                              </Badge>
                            ) : (
                              <span className="text-xs text-muted-foreground">—</span>
                            )}
                          </TableCell>
                        </TableRow>
                      ))}
                      {events.length === 0 && (
                        <TableRow>
                          <TableCell
                            colSpan={7}
                            className="py-6 text-center text-xs text-muted-foreground"
                          >
                            no events
                          </TableCell>
                        </TableRow>
                      )}
                    </TableBody>
                  </Table>
                </CardContent>
              </Card>
            </>
          )}
        </div>
      </div>
    </div>
  )
}
