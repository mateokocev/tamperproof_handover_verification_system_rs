import type { Party } from "@/lib/api"
import { short } from "@/lib/format"

const ADDRESS = /0x[0-9a-fA-F]{40}(?![0-9a-fA-F])/g
const HASH = /0x[0-9a-fA-F]{64}/g

const ROLE_LABEL: Record<string, string> = {
  COURIER: "courier",
  ORDERING_BODY: "buyer",
  SALE_BODY: "seller",
}

const roleLabel = (role: string) => ROLE_LABEL[role] ?? role.toLowerCase()

const FRIENDLY: [RegExp, (m: RegExpMatchArray) => string][] = [
  [
    /party is not active: (.+) is (SUSPENDED|REVOKED)/i,
    (m) => `${m[1]} is ${m[2].toLowerCase()}. Reactivate them in Registry, then try again.`,
  ],
  [
    /signer is not a registered party/i,
    () => "One of the parties is not registered. Register it in Registry first.",
  ],
  [
    /(\w+) must be received by a (\w+), not a (\w+)/i,
    (m) => `${m[1]} has to go to a ${roleLabel(m[2])}, not a ${roleLabel(m[3])}. Pick a different receiver.`,
  ],
  [
    /cannot go from (\w+) to (\w+)/i,
    (m) => `A shipment that is ${m[1]} cannot move back to ${m[2]}. Pick a later status.`,
  ],
  [
    /does not match current chain state/i,
    () => "This shipment changed since you opened it. The latest state is loaded now; sign the handover again.",
  ],
  [
    /order signature verification failed/i,
    () => "The order signature does not match the order. Place it again from this browser so the buyer's key signs it.",
  ],
  [
    /signature verification failed/i,
    () => "The signatures do not match this handover. Both parties' keys must be in this browser; try again.",
  ],
  [
    /could not create shipment in OMS/i,
    () => "The webshop could not reach OMS to open the shipment. Check that the oms container is running.",
  ],
  [
    /could not verify party with registry/i,
    () => "OMS could not reach the registry. Check that the registry container is running.",
  ],
]

export function findParty(parties: Party[], address?: string | null) {
  if (!address) return undefined
  const a = address.toLowerCase()
  return parties.find((p) => p.wallet_address.toLowerCase() === a)
}

export function partyName(parties: Party[], address?: string | null) {
  if (!address) return "—"
  return findParty(parties, address)?.legal_name ?? short(address, 4)
}

export function partyNameById(parties: Party[], id?: string | null) {
  if (!id) return "—"
  return parties.find((p) => p.id === id)?.legal_name ?? short(id, 4)
}

export function humanize(message: string, parties: Party[]) {
  return message
    .replace(HASH, (h) => short(h, 4))
    .replace(ADDRESS, (a) => partyName(parties, a))
}

export function friendlyError(error: unknown, parties: Party[]) {
  const message = humanize(error instanceof Error ? error.message : String(error), parties)
  for (const [pattern, render] of FRIENDLY) {
    const match = message.match(pattern)
    if (match) return render(match)
  }
  return message
}
