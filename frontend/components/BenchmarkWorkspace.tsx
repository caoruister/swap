"use client";

import { useState } from "react";
import BenchmarkBoard from "@/components/BenchmarkBoard";
import BenchmarkEvidence from "@/components/BenchmarkEvidence";
import WalletQuoteComparator from "@/components/WalletQuoteComparator";

export default function BenchmarkWorkspace() {
  const [refreshKey, setRefreshKey] = useState(0);
  return (
    <>
      <WalletQuoteComparator onSampleSubmitted={() => setRefreshKey((value) => value + 1)} />
      <BenchmarkBoard refreshKey={refreshKey} />
      <BenchmarkEvidence />
    </>
  );
}
