import type { Metadata } from "next";
import HomePage from "@/components/HomePage";

export const metadata: Metadata = {
  alternates: {
    canonical: "/",
    languages: {
      en: "/",
      "zh-Hans": "/zh",
      "x-default": "/",
    },
  },
};

export default function Home() {
  return <HomePage locale="en" />;
}
