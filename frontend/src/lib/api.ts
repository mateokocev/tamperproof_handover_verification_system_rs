const REGISTRY = import.meta.env.VITE_REGISTRY_URL ?? "http://localhost:8081"
const OMS = import.meta.env.VITE_OMS_URL ?? "http://localhost:8082"
const WEBSHOP = import.meta.env.VITE_WEBSHOP_URL ?? "http://localhost:8084"
const COURIER = import.meta.env.VITE_COURIER_URL ?? "http://localhost:8085"
const NOTIFY = import.meta.env.VITE_NOTIFY_URL ?? "http://localhost:8086"
const AUDIT = import.meta.env.VITE_AUDIT_URL ?? "http://localhost:8083"

async function http<T>(url: string, opts?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(url, {
      headers: { "content-type": "application/json" },
      ...opts,
    })
  } catch {
    throw new Error(
      `Cannot reach ${new URL(url).host}. Check that the stack is running (docker compose ps).`,
    )
  }
  if (!res.ok) {
    let msg = `${res.status} ${res.statusText}`
    try {
      const body = await res.json()
      if (body?.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  return (await res.json()) as T
}

export type RoleDescriptor = "ORDERING_BODY" | "SALE_BODY" | "COURIER"
export type PartyStatus = "ACTIVE" | "SUSPENDED" | "REVOKED"

export type Party = {
  id: string
  legal_name: string
  license_no: string
  wallet_address: string
  role_descriptor: RoleDescriptor
  status: PartyStatus
  registered_at: string
}

export type Shipment = {
  id: string
  order_ref: string
  orderer_party_id: string
  provider_party_id: string
  current_status: string
  current_custodian: string
  last_event_hash: string | null
  created_at: string
  updated_at: string
}

export type StatusEvent = {
  id: string
  shipment_id: string
  sequence_no: number
  prev_event_hash: string | null
  status: string
  from_address: string
  to_address: string
  weight_grams: number
  payload: unknown
  event_hash: string
  sig_to: string
  sig_from: string
  emitted_at: number
  created_at: string
}

export type Material = {
  id: string
  code: string
  name: string
  controlled: boolean
  unit: string
}

export type Order = {
  id: string
  order_ref: string
  orderer_party_id: string
  provider_party_id: string
  initiator_address: string
  signature: string
  created_at: string
}

export type Held = {
  shipment_id: string
  holder: string
  status: string
  sequence_no: number
}

export type Recipient = {
  id: string
  address: string
  channel: "EMAIL" | "SMS"
  target: string
}

export type Notification = {
  id: string
  event_id: string
  recipient_id: string
  channel: string
  status: string
  sent_at: string | null
  created_at: string
}

export type EventVerdict = {
  sequence_no: number
  status: string
  stored_hash: string
  recomputed_hash: string
  db_consistent: boolean
  on_chain: boolean
  on_chain_signer?: string
  on_chain_block?: number
  verdict: "VERIFIED" | "TAMPERED" | "NOT_ANCHORED" | string
}

export const api = {
  listParties: () => http<Party[]>(`${REGISTRY}/parties`),
  createParty: (p: Partial<Party>) =>
    http<Party>(`${REGISTRY}/parties`, { method: "POST", body: JSON.stringify(p) }),
  updateStatus: (address: string, status: PartyStatus) =>
    http<Party>(`${REGISTRY}/parties/${address}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    }),

  listShipments: () => http<Shipment[]>(`${OMS}/shipments`),
  createShipment: (s: Partial<Shipment>) =>
    http<Shipment>(`${OMS}/shipments`, { method: "POST", body: JSON.stringify(s) }),
  listEvents: (id: string) => http<StatusEvent[]>(`${OMS}/shipments/${id}/events`),
  appendEvent: (id: string, e: Record<string, unknown>) =>
    http<StatusEvent>(`${OMS}/shipments/${id}/events`, {
      method: "POST",
      body: JSON.stringify(e),
    }),

  listMaterials: () => http<Material[]>(`${WEBSHOP}/materials`),
  createMaterial: (m: Partial<Material>) =>
    http<Material>(`${WEBSHOP}/materials`, { method: "POST", body: JSON.stringify(m) }),
  listOrders: () => http<Order[]>(`${WEBSHOP}/orders`),
  createOrder: (o: Record<string, unknown>) =>
    http<{ order: Order; shipment: Shipment }>(`${WEBSHOP}/orders`, {
      method: "POST",
      body: JSON.stringify(o),
    }),

  listCustody: () => http<Held[]>(`${COURIER}/custody`),

  listRecipients: () => http<Recipient[]>(`${NOTIFY}/recipients`),
  createRecipient: (r: Partial<Recipient>) =>
    http<Recipient>(`${NOTIFY}/recipients`, { method: "POST", body: JSON.stringify(r) }),
  listNotifications: () => http<Notification[]>(`${NOTIFY}/notifications`),

  verifyShipment: (id: string) => http<EventVerdict[]>(`${AUDIT}/verify/shipments/${id}`),

  demoReplacePayload: (id: string, seq: number, payload: string) =>
    http<{ previous_payload: string }>(`${OMS}/demo/shipments/${id}/events/${seq}/payload`, {
      method: "PUT",
      body: JSON.stringify({ payload }),
    }),
}

export { REGISTRY, OMS, WEBSHOP, COURIER, NOTIFY, AUDIT }
