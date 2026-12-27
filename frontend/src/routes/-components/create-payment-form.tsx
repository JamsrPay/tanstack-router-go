import { FormProvider } from "react-hook-form";
import { Button } from "@/-ui/button";
import { Field } from "@/-ui/field";
import { NumberField } from "@/-ui/number-field";
import { RHFField } from "@/-ui/rhf";
import { Select } from "@/-ui/select";
import { Tabs } from "@/-ui/tabs";
import { useCreatePaymentIntent } from "../-hooks/use-create-payment-intent";
import { useCurrencyOptions } from "../-hooks/use-currency-options";
import {
  AssetTabType,
  usePaymentFormState,
} from "../-hooks/use-payment-form-state";
import type { CreatePaymentIntentFormValues } from "../-schema";
import { PricingCurrencySelectList } from "./currency-select-list";

export function CreatePaymentForm() {
  const { form, isPending, onSubmit } = useCreatePaymentIntent();
  const { assetType, setAssetType } = usePaymentFormState();
  const { currencyItems } = useCurrencyOptions();

  return (
    <FormProvider {...form}>
      <form
        onSubmit={onSubmit}
        className="flex flex-col gap-4"
      >
        <RHFField<CreatePaymentIntentFormValues>
          name="pricingAmount"
          layout="stacked"
        >
          <Field.Label>Amount</Field.Label>
          <RHFField.NumberField>
            <NumberField.Group className="bg-surface-secondary">
              <NumberField.Input autoFocus />
            </NumberField.Group>
          </RHFField.NumberField>
          <RHFField.FieldError />
        </RHFField>

        <RHFField<CreatePaymentIntentFormValues>
          name="pricingCurrency"
          layout="stacked"
        >
          <Field.Label>Currency</Field.Label>
          <RHFField.Select
            items={currencyItems}
            variant="solid"
          >
            <Select.Trigger className="bg-surface-secondary" />
            <Select.Content
              slotProps={{
                positioner: { alignItemWithTrigger: false, sideOffset: 4 },
              }}
            >
              <Tabs
                variant="solid"
                fullWidth
                value={assetType}
                onValueChange={setAssetType}
                className="flex flex-col"
              >
                <div className="sticky -top-1 z-10 bg-surface py-1">
                  <Tabs.List className="overflow-visible">
                    <Tabs.Tab value={AssetTabType.Fiat}>Fiat</Tabs.Tab>
                    <Tabs.Tab value={AssetTabType.Crypto}>Crypto</Tabs.Tab>
                    <Tabs.Indicator />
                  </Tabs.List>
                </div>
                <PricingCurrencySelectList />
              </Tabs>
            </Select.Content>
          </RHFField.Select>
          <RHFField.FieldError />
        </RHFField>

        <Button
          color="primary"
          isLoading={isPending}
          type="submit"
        >
          Submit
        </Button>
      </form>
    </FormProvider>
  );
}
