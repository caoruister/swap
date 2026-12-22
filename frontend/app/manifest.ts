import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Swap — Cross-Chain Aggregator",
    short_name: "Swap",
    description:
      "Compare cross-chain swap routes and execute non-custodially with live tracking.",
    start_url: "/",
    display: "standalone",
    background_color: "#070b14",
    theme_color: "#0b1220",
  };
}
