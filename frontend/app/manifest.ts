import type { MetadataRoute } from "next";
import { DEFAULT_BRAND_NAME } from "@/lib/brand";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: `${DEFAULT_BRAND_NAME} — Cross-Chain Aggregator`,
    short_name: DEFAULT_BRAND_NAME,
    description:
      "Compare cross-chain swap routes and execute non-custodially with live tracking.",
    start_url: "/",
    display: "standalone",
    background_color: "#070b14",
    theme_color: "#0b1220",
  };
}
