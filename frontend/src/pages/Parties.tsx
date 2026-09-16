import { useEffect, useState } from "react"
import { api, type Party, type RoleDescriptor } from "@/lib/api"
import { addWallet, findWallet } from "@/lib/wallets"
import { short } from "@/lib/format"
import { friendlyError } from "@/lib/names"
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
import { PageHeader, Field, StatusBadge, Mono } from "@/components/common"

const ROLES: RoleDescriptor[] = ["ORDERING_BODY", "SALE_BODY", "COURIER"]

export function Parties() {
  const [parties, setParties] = useState<Party[]>([])
  const [name, setName] = useState("")
  const [license, setLicense] = useState("")
  const [role, setRole] = useState<RoleDescriptor>("SALE_BODY")

  const registerAction = useBusy()
  const statusAction = useBusy()

  async function refresh() {
    try {
      setParties(await api.listParties())
    } catch (e) {
      toast.error(friendlyError(e, []))
    }
  }

  useEffect(() => {
    refresh()
  }, [])

  function register() {
    return registerAction.run(async () => {
      if (!name.trim() || !license.trim()) {
        toast.error("Enter a legal name and a license number first.")
        return
      }
      try {
        const w = addWallet(name.trim())
        const p = await api.createParty({
          legal_name: name.trim(),
          license_no: license.trim(),
          wallet_address: w.address,
          role_descriptor: role,
        })
        toast.success(`registered ${p.legal_name} → ${short(p.wallet_address)}`)
        setName("")
        setLicense("")
        await refresh()
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  async function setStatus(p: Party, status: "ACTIVE" | "SUSPENDED") {
    await api.updateStatus(p.wallet_address, status)
    await refresh()
  }

  function toggle(p: Party) {
    return statusAction.run(async () => {
      try {
        if (p.status === "ACTIVE") {
          await setStatus(p, "SUSPENDED")
          toast.warning(`${p.legal_name} is suspended. OMS now rejects handovers they sign.`, {
            duration: 10000,
            action: {
              label: "Undo",
              onClick: () => {
                setStatus(p, "ACTIVE")
                  .then(() => toast.success(`${p.legal_name} is active again`))
                  .catch((e) => toast.error(friendlyError(e, parties)))
              },
            },
          })
        } else {
          await setStatus(p, "ACTIVE")
          toast.success(`${p.legal_name} is active again`)
        }
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  return (
    <div className="space-y-6 p-6">
      <PageHeader
        title="Registry"
        subtitle="Licensed parties — each is issued a local secp256k1 wallet"
      />
      <div className="grid gap-6 lg:grid-cols-3">
        <Card className="lg:col-span-1">
          <CardHeader>
            <CardTitle className="text-sm">Register party</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <Field label="Legal name">
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. Acme Pharma"
              />
            </Field>
            <Field label="License no">
              <Input
                value={license}
                onChange={(e) => setLicense(e.target.value)}
                placeholder="e.g. LIC-001"
                spellCheck={false}
              />
            </Field>
            <Field label="Role" group>
              <div className="flex gap-1">
                {ROLES.map((r) => (
                  <button
                    key={r}
                    type="button"
                    aria-pressed={role === r}
                    onClick={() => setRole(r)}
                    className={cn(
                      "flex-1 rounded border px-2 py-1.5 text-xs transition-colors",
                      role === r
                        ? "bg-primary text-primary-foreground"
                        : "text-muted-foreground hover:bg-accent",
                    )}
                  >
                    {r.replace("_", " ")}
                  </button>
                ))}
              </div>
            </Field>
            <Button onClick={register} disabled={registerAction.busy} className="w-full">
              {registerAction.busy ? "Registering…" : "Generate wallet & register"}
            </Button>
            <p className="text-xs text-muted-foreground">
              A new wallet is generated in your browser; its address is registered and
              signs this party's events. The private key stays in this browser, which
              stands in for each party's own device.
            </p>
          </CardContent>
        </Card>

        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle className="text-sm">Parties · {parties.length}</CardTitle>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Role</TableHead>
                  <TableHead>Address</TableHead>
                  <TableHead>Key</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Action</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {parties.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell>
                      {p.legal_name}
                      <div className="text-xs text-muted-foreground">{p.license_no}</div>
                    </TableCell>
                    <TableCell>
                      <Badge variant="outline" className="text-xs">
                        {p.role_descriptor}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <Mono>{short(p.wallet_address)}</Mono>
                    </TableCell>
                    <TableCell>
                      {findWallet(p.wallet_address) ? (
                        <Badge
                          variant="outline"
                          className="border-emerald-500/30 text-xs text-emerald-400"
                        >
                          in this browser
                        </Badge>
                      ) : (
                        <span className="text-xs text-muted-foreground">not here</span>
                      )}
                    </TableCell>
                    <TableCell>
                      <StatusBadge status={p.status} />
                    </TableCell>
                    <TableCell className="text-right">
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => toggle(p)}
                        disabled={statusAction.busy}
                        className={cn(
                          p.status === "ACTIVE" &&
                            "border-amber-500/40 text-amber-400 hover:bg-amber-500/10 hover:text-amber-300",
                        )}
                      >
                        {p.status === "ACTIVE" ? "Suspend" : "Reactivate"}
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
                {parties.length === 0 && (
                  <TableRow>
                    <TableCell
                      colSpan={6}
                      className="py-8 text-center text-sm text-muted-foreground"
                    >
                      No parties registered yet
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
