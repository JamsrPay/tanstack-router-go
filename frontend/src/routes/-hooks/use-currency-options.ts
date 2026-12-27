import { fetchCryptoAssets } from "@/lib/api";
import { FIAT_CURRENCIES, FIAT_CURRENCY_ITEMS } from "@/lib/currencies";
import { queryOptions, useQuery } from "@tanstack/react-query";
import { useMemo } from "react";

export const cryptoAssetsQueryOptions = queryOptions({
  queryKey: ["assets"],
  queryFn: fetchCryptoAssets,
  staleTime: 1000 * 60 * 5,
});

export function useCurrencyOptions() {
  const assetsQuery = useQuery(cryptoAssetsQueryOptions);
  const assets = assetsQuery.data ?? [];

  const currencyItems = useMemo(() => {
    const cryptoEntries = assets.map((asset) => [asset.id, asset.symbol]);
    return {
      ...FIAT_CURRENCY_ITEMS,
      ...Object.fromEntries(cryptoEntries),
    };
  }, [assets]);

  return {
    fiatCurrencies: FIAT_CURRENCIES,
    assets,
    currencyItems,
    isAssetsLoading: assetsQuery.isLoading,
    isAssetsError: assetsQuery.isError,
  };
}
