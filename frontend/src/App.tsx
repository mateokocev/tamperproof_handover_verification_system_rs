import { useEffect, useRef, useState } from "react"
import { Sidebar, TAB_KEYS, type TabKey } from "@/components/layout/Sidebar"
import { Dashboard } from "@/pages/Dashboard"
import { Parties } from "@/pages/Parties"
import { Shipments } from "@/pages/Shipments"
import { Webshop } from "@/pages/Webshop"
import { Courier } from "@/pages/Courier"
import { Notify } from "@/pages/Notify"
import { AuditChain } from "@/pages/AuditChain"

function tabFromHash(): TabKey {
  const key = window.location.hash.replace(/^#\/?/, "")
  return TAB_KEYS.includes(key as TabKey) ? (key as TabKey) : "dashboard"
}

export default function App() {
  const [tab, setTab] = useState<TabKey>(tabFromHash)
  const mainRef = useRef<HTMLElement>(null)

  useEffect(() => {
    const onHashChange = () => setTab(tabFromHash())
    window.addEventListener("hashchange", onHashChange)
    return () => window.removeEventListener("hashchange", onHashChange)
  }, [])

  return (
    <div className="relative flex h-screen w-screen overflow-hidden bg-background text-foreground">
      <button
        type="button"
        onClick={() => mainRef.current?.focus()}
        className="sr-only focus:not-sr-only focus:absolute focus:left-2 focus:top-2 focus:z-50 focus:rounded-md focus:bg-primary focus:px-3 focus:py-2 focus:text-sm focus:text-primary-foreground"
      >
        Skip to content
      </button>
      <Sidebar active={tab} />
      <main key={tab} ref={mainRef} tabIndex={-1} className="flex-1 overflow-auto">
        {tab === "dashboard" && <Dashboard />}
        {tab === "registry" && <Parties />}
        {tab === "oms" && <Shipments />}
        {tab === "webshop" && <Webshop />}
        {tab === "courier" && <Courier />}
        {tab === "notification" && <Notify />}
        {tab === "audit" && <AuditChain />}
      </main>
    </div>
  )
}
