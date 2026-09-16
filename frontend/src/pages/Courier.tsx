import { useCallback, useEffect, useState } from "react"
import { api, type Held, type Party, type Shipment } from "@/lib/api"
import { short } from "@/lib/format"
import { partyName } from "@/lib/names"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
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
import { PageHeader } from "@/components/common"

export function Courier() {
  const [board, setBoard] = useState<Held[]>([])
  const [parties, setParties] = useState<Party[]>([])
  const [shipments, setShipments] = useState<Shipment[]>([])

  const refresh = useCallback(async () => {
    try {
      const [custody, ships] = await Promise.all([api.listCustody(), api.listShipments()])
      setBoard(custody)
      setShipments(ships)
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

  const orderRefFor = (id: string) => shipments.find((s) => s.id === id)?.order_ref ?? short(id, 4)

  return (
    <div className="space-y-6 p-6">
      <PageHeader
        title="Courier"
        subtitle="Live custody board — an in-memory read-model rebuilt from the event stream"
      />
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-sm">Custody · {board.length} shipment(s)</CardTitle>
          <Button variant="outline" size="sm" onClick={refresh}>
            Refresh
          </Button>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Shipment</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Held by</TableHead>
                <TableHead>Handovers</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {board.map((h) => (
                <TableRow key={h.shipment_id}>
                  <TableCell className="font-medium">{orderRefFor(h.shipment_id)}</TableCell>
                  <TableCell>
                    <Badge variant="outline" className="text-xs">
                      {h.status}
                    </Badge>
                  </TableCell>
                  <TableCell>{partyName(parties, h.holder)}</TableCell>
                  <TableCell className="tabular-nums">{h.sequence_no + 1}</TableCell>
                </TableRow>
              ))}
              {board.length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} className="py-6 text-center text-xs text-muted-foreground">
                    no shipments tracked yet
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}
