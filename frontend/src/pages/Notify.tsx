import { useCallback, useEffect, useState } from "react"
import { api, type Notification, type Recipient, type Party } from "@/lib/api"
import { short, ts } from "@/lib/format"
import { friendlyError, partyName } from "@/lib/names"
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

export function Notify() {
  const [recipients, setRecipients] = useState<Recipient[]>([])
  const [notifications, setNotifications] = useState<Notification[]>([])
  const [parties, setParties] = useState<Party[]>([])

  const [address, setAddress] = useState("")
  const [channel, setChannel] = useState("EMAIL")
  const [target, setTarget] = useState("")

  const addAction = useBusy()

  const refresh = useCallback(async () => {
    try {
      setRecipients(await api.listRecipients())
      setNotifications(await api.listNotifications())
    } catch (e) {
      toast.error((e as Error).message)
    }
  }, [])

  useEffect(() => {
    api.listParties().then(setParties).catch(() => {})
    refresh()
    const t = setInterval(refresh, 4000)
    return () => clearInterval(t)
  }, [refresh])

  function addRecipient() {
    return addAction.run(async () => {
      if (!address || !target.trim()) {
        toast.error("Pick a party and enter where to send the notification.")
        return
      }
      try {
        await api.createRecipient({ address, channel: channel as "EMAIL" | "SMS", target: target.trim() })
        toast.success(`${partyName(parties, address)} will be notified by ${channel} at ${target.trim()}`)
        setTarget("")
        await refresh()
      } catch (e) {
        toast.error(friendlyError(e, parties))
      }
    })
  }

  const recipientFor = (id: string) => recipients.find((r) => r.id === id)
  const isEmail = channel === "EMAIL"

  return (
    <div className="space-y-6 p-6">
      <PageHeader
        title="Notifications"
        subtitle="A second, independent consumer of the event stream — fan-out alongside the audit writer"
      />
      <div className="grid gap-6 lg:grid-cols-[22rem_1fr]">
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Register recipient</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <Field label="Party address">
              <select
                value={address}
                onChange={(e) => setAddress(e.target.value)}
                className="h-9 w-full rounded-md border bg-transparent px-2 text-sm"
              >
                <option value="">—</option>
                {parties.map((p) => (
                  <option key={p.id} value={p.wallet_address}>
                    {p.legal_name} ({short(p.wallet_address, 4)})
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Channel">
              <select
                value={channel}
                onChange={(e) => setChannel(e.target.value)}
                className="h-9 w-full rounded-md border bg-transparent px-2 text-sm"
              >
                <option value="EMAIL">EMAIL</option>
                <option value="SMS">SMS</option>
              </select>
            </Field>
            <Field label="Target">
              <Input
                type={isEmail ? "email" : "tel"}
                inputMode={isEmail ? "email" : "tel"}
                spellCheck={false}
                value={target}
                onChange={(e) => setTarget(e.target.value)}
                placeholder={isEmail ? "e.g. ops@pharma.example" : "e.g. +385 91 123 4567"}
              />
            </Field>
            <Button className="w-full" onClick={addRecipient} disabled={addAction.busy}>
              {addAction.busy ? "Registering…" : "Register"}
            </Button>
            <div className="space-y-1 pt-1 text-xs">
              <div className="text-muted-foreground">{recipients.length} recipient(s)</div>
              {recipients.map((r) => (
                <div key={r.id} className="flex justify-between gap-2">
                  <span className="truncate">{partyName(parties, r.address)}</span>
                  <span className="truncate text-muted-foreground">
                    {r.channel} · {r.target}
                  </span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Notification feed · {notifications.length}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Time</TableHead>
                  <TableHead>Party</TableHead>
                  <TableHead>Channel</TableHead>
                  <TableHead>Target</TableHead>
                  <TableHead>Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {notifications.map((n) => {
                  const r = recipientFor(n.recipient_id)
                  return (
                    <TableRow key={n.id}>
                      <TableCell className="text-xs tabular-nums text-muted-foreground">
                        {ts(n.created_at)}
                      </TableCell>
                      <TableCell>{partyName(parties, r?.address)}</TableCell>
                      <TableCell>
                        <Badge variant="outline" className="text-xs">
                          {n.channel}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-xs">{r?.target ?? "—"}</TableCell>
                      <TableCell>
                        <Badge
                          variant="outline"
                          title="No real email or SMS is sent in this proof of concept"
                          className="border-emerald-500/30 text-xs text-emerald-400"
                        >
                          {n.status === "SENT" ? "sent (simulated)" : n.status.toLowerCase()}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  )
                })}
                {notifications.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={5} className="py-6 text-center text-xs text-muted-foreground">
                      no notifications yet — append an event whose party has a recipient
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
            <p className="text-xs text-muted-foreground">
              Delivery is simulated: the service records who would be notified, but no real email
              or SMS leaves the system.
            </p>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
