import { CircularProgress } from "@/-ui/circular-progress";
import { Tabs } from "@/-ui/tabs";
import { Text } from "@/-ui/text";
import { useCurrencyOptions } from "../-hooks/use-currency-options";
import { CryptoCurrencySelectItem } from "./crypto-currency-select-item";
import { FiatCurrencySelectItem } from "./fiat-currency-select-item";

export function PricingCurrencySelectList() {
  const { fiatCurrencies, assets, isAssetsLoading, isAssetsError } =
    useCurrencyOptions();

  return (
    <>
      <Tabs.Panel
        value="fiat"
        className="p-0 flex flex-col gap-0.5"
      >
        {fiatCurrencies.map((item) => (
          <FiatCurrencySelectItem
            key={item.code}
            item={item}
          />
        ))}
      </Tabs.Panel>
      <Tabs.Panel
        value="crypto"
        className="p-0 flex flex-col gap-0.5"
      >
        {isAssetsLoading ? (
          <div className="flex justify-center py-4">
            <CircularProgress />
          </div>
        ) : isAssetsError ? (
          <Text
            variant="caption"
            className="py-3 text-center text-foreground-secondary"
          >
            Failed to load crypto currencies
          </Text>
        ) : (
          assets.map((item) => (
            <CryptoCurrencySelectItem
              key={item.id}
              item={item}
            />
          ))
        )}
      </Tabs.Panel>
    </>
  );
}
