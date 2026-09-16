import { useCallback, useEffect, useState } from "react"
import { api, type Party, type Shipment, type EventVerdict, type StatusEvent } from "@/lib/api"
import { friendlyError, partyName } from "@/lib/names"
import { useBusy } from "@/lib/useBusy"
import { cn } from "@/lib/utils"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { toast } from "sonner"
import { PageHeader, Mono } from "@/components/common"

const VERDICT_STYLES: Record<string, string> = {
  VERIFIED: "border-emerald-500/30 text-emerald-400",
  TAMPERED: "border-red-500/30 text-red-400",
  NOT_ANCHORED: "border-amber-500/30 text-amber-400",
}

const TAMPER_KEY = "handover.tampered"

function loadTampered(): Record<string, string> {
  try {
    return JSON.parse(localStorage.getItem(TAMPER_KEY) ?? "{}") as Record<string, string>
  } catch {
    return {}
  }
}

function saveTampered(tampered: Record<string, string>) {
  try {
    localStorage.setItem(TAMPER_KEY, JSON.stringify(tampered))
  } catch {
    return
  }
}

export function AuditChain() {
  const [parties, setParties] = useState<Party[]>([])
  const [shipments, setShipments] = useState<Shipment[]>([])
  const [selected, setSelected] = useState("")
  const [verdicts, setVerdicts] = useState<EventVerdict[]>([])
  const [events, setEvents] = useState<StatusEvent[]>([])
  const [tampered, setTampered] = useState<Record<string, string>>(loadTampered)
  const [loading, setLoading] = useState(false)

  const demoAction = useBusy()

  const loadShipments = useCallback(() => {
    api.listShipments().then(setShipments).catch((e) => toast.error((e as Error).message))
  }, [])

  useEffect(() => {
    api.listParties().then(setParties).catch(() => {})
    loadShipments()
    const t = setInterval(loadShipments, 4000)
    return () => clearInterval(t)
  }, [loadShipments])

  const verify = useCallback(async (id: string) => {
    setSelected(id)
    setLoading(true)
    try {
      const [v, e] = await Promise.all([api.verifyShipment(id), api.listEvents(id)])
      setVerdicts(v)
      setEvents(e)
    } catch (e) {
      toast.error((e as Error).message)
      setVerdicts([])
      setEvents([])
    } finally {
      setLoading(false)
    }
  }, [])

  function updateTampered(next: Record<string, string>) {
    setTampered(next)
    saveTampered(next)
  }

  function tamper(seq: number) {
    return demoAction.run(async () => {
      const ev = events.find((e) => e.sequence_no === seq)
      if (!ev) return
      const forged = { ...((ev.payload ?? {}) as Record<string, unknown>) }
      forged.temperature_c = Number(forged.temperature_c ?? 0) + 21
      const key = `${selected}:${seq}`
      try {
        const res = await api.demoReplacePayload(selected, seq, JSON.stringify(forged))
        updateTampered({ ...tampered, [key]: tampered[key] ?? res.previous_payload })
        toast.warning(`event #${seq}: temperature forged to ${forged.temperature_c} °C in the OMS database`)
        await verify(selected)
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  function restore(seq: number) {
    return demoAction.run(async () => {
      const key = `${selected}:${seq}`
      const original = tampered[key]
      if (original === undefined) return
      try {
        await api.demoReplacePayload(selected, seq, original)
        const next = { ...tampered }
        delete next[key]
        updateTampered(next)
        toast.success(`event #${seq} restored to its original payload`)
        await verify(selected)
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  const temperatureOf = (seq: number) => {
    const payload = events.find((e) => e.sequence_no === seq)?.payload as
      | { temperature_c?: number }
      | undefined
    return payload?.temperature_c
  }

  return (
    <div className="space-y-6 p-6">
      <PageHeader
        title="Audit Chain"
        subtitle="Recompute each event's hash from the OMS database and compare it to the immutable on-chain record"
      />
      <div className="grid gap-6 lg:grid-cols-[20rem_1fr]">
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Shipments · {shipments.length}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-1">
            {shipments.map((s) => (
              <button
                key={s.id}
                onClick={() => verify(s.id)}
                className={cn(
                  "w-full rounded border px-3 py-2 text-left text-xs transition-colors",
                  selected === s.id ? "bg-accent" : "hover:bg-accent/50",
                )}
              >
                <div className="flex items-center justify-between">
                  <span className="font-medium">{s.order_ref}</span>
                  <Badge variant="outline" className="text-xs">
                    {s.current_status}
                  </Badge>
                </div>
              </button>
            ))}
            {shipments.length === 0 && (
              <div className="py-6 text-center text-xs text-muted-foreground">no shipments</div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0">
            <CardTitle className="text-sm">
              Verification {loading && "· checking…"}
            </CardTitle>
            {selected && (
              <Button variant="outline" size="sm" onClick={() => verify(selected)} disabled={loading}>
                {loading ? "Checking…" : "Verify again"}
              </Button>
            )}
          </CardHeader>
          <CardContent className="space-y-3">
            {!selected && (
              <div className="py-16 text-center text-sm text-muted-foreground">
                Select a shipment to verify its events against the blockchain
              </div>
            )}
            {selected && (
              <>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="w-8">#</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Temp</TableHead>
                      <TableHead>DB hash ok</TableHead>
                      <TableHead>On-chain</TableHead>
                      <TableHead>Verdict</TableHead>
                      <TableHead className="text-right">Demo</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {verdicts.map((v) => {
                      const isTampered = tampered[`${selected}:${v.sequence_no}`] !== undefined
                      const temp = temperatureOf(v.sequence_no)
                      return (
                        <TableRow key={v.sequence_no}>
                          <TableCell className="tabular-nums">{v.sequence_no}</TableCell>
                          <TableCell>
                            <Badge variant="outline" className="text-xs">
                              {v.status}
                            </Badge>
                          </TableCell>
                          <TableCell className="tabular-nums text-xs">
                            {temp === undefined ? "—" : `${temp} °C`}
                          </TableCell>
                          <TableCell>{v.db_consistent ? "✓" : "✗"}</TableCell>
                          <TableCell>
                            {v.on_chain ? (
                              <Mono>
                                block {v.on_chain_block} · signed by {partyName(parties, v.on_chain_signer)}
                              </Mono>
                            ) : (
                              "—"
                            )}
                          </TableCell>
                          <TableCell>
                            <Badge variant="outline" className={cn("text-xs", VERDICT_STYLES[v.verdict])}>
                              {v.verdict}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-right">
                            {isTampered ? (
                              <Button
                                size="sm"
                                variant="outline"
                                onClick={() => restore(v.sequence_no)}
                                disabled={demoAction.busy || loading}
                              >
                                Restore
                              </Button>
                            ) : (
                              <Button
                                size="sm"
                                variant="ghost"
                                onClick={() => tamper(v.sequence_no)}
                                disabled={demoAction.busy || loading}
                              >
                                Tamper
                              </Button>
                            )}
                          </TableCell>
                        </TableRow>
                      )
                    })}
                    {!loading && verdicts.length === 0 && (
                      <TableRow>
                        <TableCell colSpan={7} className="py-6 text-center text-xs text-muted-foreground">
                          no events
                        </TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </Table>
                <p className="text-xs text-muted-foreground">
                  Tamper rewrites the event's temperature directly in the OMS database, bypassing the
                  API — like a malicious database admin. The recomputed hash no longer matches the one
                  anchored on-chain, so the event shows TAMPERED. Restore puts the original record back.
                </p>
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
