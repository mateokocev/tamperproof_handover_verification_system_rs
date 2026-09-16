import { useCallback, useEffect, useState } from "react"
import type { Hex } from "viem"
import { privateKeyToAccount } from "viem/accounts"
import { api, type Material, type Order, type Party } from "@/lib/api"
import { payloadHash } from "@/lib/signing"
import { findWallet } from "@/lib/wallets"
import { short, ts } from "@/lib/format"
import { friendlyError, partyNameById } from "@/lib/names"
import { useBusy } from "@/lib/useBusy"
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
import { PageHeader, Field } from "@/components/common"

function Select({
  value,
  onChange,
  children,
  ...rest
}: {
  value: string
  onChange: (v: string) => void
  children: React.ReactNode
} & Omit<React.ComponentProps<"select">, "value" | "onChange" | "children">) {
  return (
    <select
      {...rest}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="h-9 w-full rounded-md border bg-transparent px-2 text-sm"
    >
      {children}
    </select>
  )
}

export function Webshop() {
  const [parties, setParties] = useState<Party[]>([])
  const [materials, setMaterials] = useState<Material[]>([])
  const [orders, setOrders] = useState<Order[]>([])

  const [code, setCode] = useState("")
  const [matName, setMatName] = useState("")

  const [orderRef, setOrderRef] = useState("")
  const [ordererId, setOrdererId] = useState("")
  const [providerId, setProviderId] = useState("")
  const [materialId, setMaterialId] = useState("")
  const [quantity, setQuantity] = useState("1")

  const materialAction = useBusy()
  const orderAction = useBusy()

  const refresh = useCallback(async () => {
    try {
      setMaterials(await api.listMaterials())
      setOrders(await api.listOrders())
    } catch (e) {
      toast.error((e as Error).message)
    }
  }, [])

  useEffect(() => {
    api.listParties().then(setParties).catch((e) => toast.error((e as Error).message))
    refresh()
  }, [refresh])

  function addMaterial() {
    return materialAction.run(async () => {
      if (!code.trim() || !matName.trim()) {
        toast.error("code and name are required")
        return
      }
      try {
        await api.createMaterial({ code: code.trim(), name: matName.trim() })
        toast.success(`material ${code.trim()} added`)
        setCode("")
        setMatName("")
        await refresh()
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  function placeOrder() {
    return orderAction.run(async () => {
      const orderer = parties.find((p) => p.id === ordererId)
      const provider = parties.find((p) => p.id === providerId)
      if (!orderRef.trim() || !orderer || !provider || !materialId) {
        toast.error("order ref, orderer, provider and material are required")
        return
      }
      const wallet = findWallet(orderer.wallet_address)
      if (!wallet) {
        toast.error("no local wallet for the orderer — register that party first")
        return
      }
      const items = [{ material_id: materialId, quantity: Number(quantity || "1") }]
      const ph = payloadHash(JSON.stringify({ order_ref: orderRef.trim(), items }))
      try {
        const account = privateKeyToAccount(wallet.privateKey)
        const signature: Hex = await account.signMessage({ message: { raw: ph } })
        const res = await api.createOrder({
          order_ref: orderRef.trim(),
          orderer_party_id: orderer.id,
          provider_party_id: provider.id,
          provider_address: provider.wallet_address,
          initiator_address: orderer.wallet_address,
          signature,
          payload_hash: ph,
          items,
        })
        toast.success(
          `order ${res.order.order_ref} signed by ${orderer.legal_name} — shipment opened in OMS with ${provider.legal_name} as holder`,
        )
        setOrderRef("")
        await refresh()
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  const orderers = parties.filter((p) => p.role_descriptor === "ORDERING_BODY")
  const providers = parties.filter((p) => p.role_descriptor === "SALE_BODY")

  return (
    <div className="space-y-6 p-6">
      <PageHeader
        title="Webshop"
        subtitle="Order intake — a signed order originates the OMS shipment (service-to-service)"
      />
      <div className="grid gap-6 lg:grid-cols-[22rem_1fr]">
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">Catalog</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <Field label="Code">
                <Input value={code} onChange={(e) => setCode(e.target.value)} placeholder="e.g. MED-001" />
              </Field>
              <Field label="Name">
                <Input value={matName} onChange={(e) => setMatName(e.target.value)} placeholder="e.g. Insulin" />
              </Field>
              <Button className="w-full" onClick={addMaterial} disabled={materialAction.busy}>
                {materialAction.busy ? "Adding…" : "Add material"}
              </Button>
              <div className="space-y-1 pt-1">
                {materials.map((m) => (
                  <div key={m.id} className="flex justify-between text-xs">
                    <span className="font-medium">{m.code}</span>
                    <span className="text-muted-foreground">{m.name}</span>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-sm">New order</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <Field label="Order ref">
                <Input value={orderRef} onChange={(e) => setOrderRef(e.target.value)} placeholder="e.g. ORD-100" />
              </Field>
              <Field label="Orderer (buyer)">
                <Select value={ordererId} onChange={setOrdererId}>
                  <option value="">—</option>
                  {orderers.map((p) => {
                    const missingKey = !findWallet(p.wallet_address)
                    return (
                      <option key={p.id} value={p.id} disabled={missingKey}>
                        {p.legal_name} ({short(p.wallet_address, 4)}){missingKey ? " · no key" : ""}
                      </option>
                    )
                  })}
                </Select>
              </Field>
              <Field label="Provider (seller)">
                <Select value={providerId} onChange={setProviderId}>
                  <option value="">—</option>
                  {providers.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.legal_name} ({short(p.wallet_address, 4)})
                    </option>
                  ))}
                </Select>
              </Field>
              <div className="grid grid-cols-[1fr_5rem] gap-2">
                <Field label="Material">
                  <Select value={materialId} onChange={setMaterialId}>
                    <option value="">—</option>
                    {materials.map((m) => (
                      <option key={m.id} value={m.id}>
                        {m.code}
                      </option>
                    ))}
                  </Select>
                </Field>
                <Field label="Qty">
                  <Input value={quantity} onChange={(e) => setQuantity(e.target.value)} />
                </Field>
              </div>
              <Button className="w-full" onClick={placeOrder} disabled={orderAction.busy}>
                {orderAction.busy ? "Signing…" : "Sign & place order"}
              </Button>
            </CardContent>
          </Card>
        </div>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Orders · {orders.length}</CardTitle>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Order ref</TableHead>
                  <TableHead>Buyer</TableHead>
                  <TableHead>Seller</TableHead>
                  <TableHead>Signature</TableHead>
                  <TableHead>Placed</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {orders.map((o) => (
                  <TableRow key={o.id}>
                    <TableCell className="font-medium">{o.order_ref}</TableCell>
                    <TableCell>{partyNameById(parties, o.orderer_party_id)}</TableCell>
                    <TableCell>{partyNameById(parties, o.provider_party_id)}</TableCell>
                    <TableCell>
                      <Badge
                        variant="outline"
                        title={o.signature}
                        className="border-emerald-500/30 text-xs text-emerald-400"
                      >
                        signed by buyer
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs tabular-nums text-muted-foreground">
                      {ts(o.created_at)}
                    </TableCell>
                  </TableRow>
                ))}
                {orders.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={5} className="py-6 text-center text-xs text-muted-foreground">
                      no orders yet
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
