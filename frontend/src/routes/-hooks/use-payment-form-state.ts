import { useState } from "react";

export enum AssetTabType {
  Fiat = "fiat",
  Crypto = "crypto",
}

export function usePaymentFormState() {
  const [assetType, setAssetType] = useState<AssetTabType>(AssetTabType.Fiat);

  return {
    assetType,
    setAssetType,
  };
}
