import SiteHeader from "@/components/SiteHeader";
import SwapWidget from "@/components/SwapWidget";
import { RouteIcon, ShieldIcon, SparkIcon } from "@/components/icons";

const FEATURES = [
  {
    title: "Best route first",
    description:
      "Quotes are normalized across providers and ranked by executable output amount.",
    icon: RouteIcon,
  },
  {
    title: "Non-custodial by design",
    description:
      "Your wallet signs every transaction. The platform never holds or controls funds.",
    icon: ShieldIcon,
  },
  {
    title: "Provider-aware",
    description:
      "Mock demo quotes are clearly flagged and excluded from best-route selection.",
    icon: SparkIcon,
  },
];

export default function Home() {
  return (
    <div className="min-h-screen">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl px-4 pb-16 pt-10 sm:px-6 sm:pt-14">
        <section className="mx-auto max-w-3xl text-center">
          <span className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-[11px] font-medium uppercase tracking-[0.2em] text-sky-300/90">
            <SparkIcon className="h-3.5 w-3.5" />
            Multi-provider routing
          </span>
          <h1 className="mt-5 text-balance text-4xl font-semibold tracking-tight text-white sm:text-5xl lg:text-6xl">
            One swap.{" "}
            <span className="bg-gradient-to-r from-sky-300 via-indigo-300 to-fuchsia-300 bg-clip-text text-transparent">
              Every chain.
            </span>
          </h1>
          <p className="mx-auto mt-4 max-w-2xl text-balance text-sm leading-relaxed text-slate-400 sm:text-base">
            Compare live cross-chain routes from LI.FI, Rango and leading DEX
            aggregators — with real output amounts, fees and ETA before you sign
            anything.
          </p>
        </section>

        <div className="mt-10">
          <SwapWidget />
        </div>

        <section className="mt-12 grid gap-4 sm:grid-cols-3">
          {FEATURES.map(({ title, description, icon: Icon }) => (
            <div
              key={title}
              className="rounded-2xl border border-white/[0.07] bg-white/[0.025] p-4"
            >
              <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-sky-400/20 bg-sky-400/10 text-sky-300">
                <Icon className="h-4 w-4" />
              </div>
              <h2 className="mt-3 text-sm font-semibold text-white">{title}</h2>
              <p className="mt-1.5 text-xs leading-relaxed text-slate-500">
                {description}
              </p>
            </div>
          ))}
        </section>
      </main>

      <footer className="mx-auto w-full max-w-6xl border-t border-white/[0.06] px-4 py-6 text-center text-[11px] leading-relaxed text-slate-600 sm:px-6">
        Quotes are indicative only and are not an offer or financial advice. Cross-chain
        transfers involve third-party bridge and DEX risk.
      </footer>
    </div>
  );
}
