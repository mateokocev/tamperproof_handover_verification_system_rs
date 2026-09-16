import { newWallet, type Wallet } from "./signing"

const KEY = "handover.wallets"

export function loadWallets(): Wallet[] {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? "[]") as Wallet[]
  } catch {
    return []
  }
}

function save(wallets: Wallet[]) {
  localStorage.setItem(KEY, JSON.stringify(wallets))
}

export function addWallet(name: string): Wallet {
  const w = newWallet(name)
  const wallets = loadWallets()
  wallets.push(w)
  save(wallets)
  return w
}

export function findWallet(address: string): Wallet | undefined {
  return loadWallets().find(
    (w) => w.address.toLowerCase() === address.toLowerCase(),
  )
}
