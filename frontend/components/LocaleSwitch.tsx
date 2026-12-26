"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useLocale, useT } from "@/components/LocaleProvider";
import { localeSwitchHref } from "@/lib/i18n";

// Needs Suspense around it: usePathname opts the subtree out of static
// prerendering on dynamic routes.
export default function LocaleSwitch({ className }: { className?: string }) {
  const tr = useT();
  const locale = useLocale();
  const pathname = usePathname();
  return (
    <Link
      href={localeSwitchHref(locale, pathname ?? undefined)}
      aria-label={tr("lang.switchAria")}
      className={className}
    >
      {tr("lang.switch")}
    </Link>
  );
}
