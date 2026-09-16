import { useEffect, useState } from "react"
import { api, type Party, type Shipment } from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import { PageHeader, Stat } from "@/components/common"
import { toast } from "sonner"

const STATUSES = ["CREATED", "RECEIVED", "PREPARED", "PICKED_UP", "IN_TRANSIT", "DELIVERED"]

const chartConfig = {
  count: { label: "count", color: "var(--chart-1)" },
} satisfies ChartConfig

export function Dashboard() {
  const [parties, setParties] = useState<Party[]>([])
  const [shipments, setShipments] = useState<Shipment[]>([])

  useEffect(() => {
    const load = () =>
      Promise.all([api.listParties(), api.listShipments()])
        .then(([p, s]) => {
          setParties(p)
          setShipments(s)
        })
        .catch((e) => toast.error((e as Error).message))
    load()
    const t = setInterval(load, 4000)
    return () => clearInterval(t)
  }, [])

  const active = parties.filter((p) => p.status === "ACTIVE").length
  const delivered = shipments.filter((s) => s.current_status === "DELIVERED").length

  const byStatus = STATUSES.map((st) => ({
    status: st.replace("_", " ").toLowerCase(),
    count: shipments.filter((s) => s.current_status === st).length,
  }))

  const byRole = ["ORDERING_BODY", "SALE_BODY", "COURIER"].map((r) => ({
    role: r.replace("_BODY", "").toLowerCase(),
    count: parties.filter((p) => p.role_descriptor === r).length,
  }))

  return (
    <div className="space-y-6 p-6">
      <PageHeader
        title="Overview"
        subtitle="Live system state across the registry and OMS"
      />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Stat label="parties" value={parties.length} />
        <Stat label="active" value={active} />
        <Stat label="shipments" value={shipments.length} />
        <Stat label="delivered" value={delivered} />
      </div>
      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Shipments by status</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartContainer config={chartConfig} className="h-56 w-full">
              <BarChart data={byStatus}>
                <CartesianGrid vertical={false} />
                <XAxis dataKey="status" tickLine={false} axisLine={false} fontSize={12} />
                <YAxis allowDecimals={false} width={24} tickLine={false} axisLine={false} fontSize={12} />
                <ChartTooltip content={<ChartTooltipContent />} />
                <Bar dataKey="count" fill="var(--color-count)" radius={3} />
              </BarChart>
            </ChartContainer>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle className="text-sm">Parties by role</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartContainer config={chartConfig} className="h-56 w-full">
              <BarChart data={byRole}>
                <CartesianGrid vertical={false} />
                <XAxis dataKey="role" tickLine={false} axisLine={false} fontSize={12} />
                <YAxis allowDecimals={false} width={24} tickLine={false} axisLine={false} fontSize={12} />
                <ChartTooltip content={<ChartTooltipContent />} />
                <Bar dataKey="count" fill="var(--color-count)" radius={3} />
              </BarChart>
            </ChartContainer>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
