import { generatePrivateKey, privateKeyToAccount } from "viem/accounts"
import { keccak256, toBytes, type Address, type Hex } from "viem"

export type Wallet = {
  name: string
  address: Address
  privateKey: Hex
}

export const ZERO_HASH: Hex =
  "0x0000000000000000000000000000000000000000000000000000000000000000"

export const ZERO_ADDRESS: Address = "0x0000000000000000000000000000000000000000"

const domain = {
  name: "HandoverVerification",
  version: "1",
  chainId: 31337,
  verifyingContract: ZERO_ADDRESS,
} as const

const types = {
  HandoverEvent: [
    { name: "orderId", type: "string" },
    { name: "sequenceNo", type: "uint256" },
    { name: "prevEventHash", type: "bytes32" },
    { name: "status", type: "string" },
    { name: "from", type: "address" },
    { name: "to", type: "address" },
    { name: "weightGrams", type: "uint256" },
    { name: "payloadHash", type: "bytes32" },
    { name: "emittedAt", type: "uint256" },
  ],
} as const

export function newWallet(name: string): Wallet {
  const privateKey = generatePrivateKey()
  const account = privateKeyToAccount(privateKey)
  return { name, address: account.address, privateKey }
}

export function payloadHash(payload: string): Hex {
  return keccak256(toBytes(payload))
}

export type EventMessage = {
  orderId: string
  sequenceNo: bigint
  prevEventHash: Hex
  status: string
  from: Address
  to: Address
  weightGrams: bigint
  payloadHash: Hex
  emittedAt: bigint
}

export async function signEvent(privateKey: Hex, message: EventMessage): Promise<Hex> {
  const account = privateKeyToAccount(privateKey)
  return account.signTypedData({
    domain,
    types,
    primaryType: "HandoverEvent",
    message,
  })
}
