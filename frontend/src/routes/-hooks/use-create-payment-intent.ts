import { createPaymentIntent, getSafeCheckoutUrl } from "@/lib/api";
import { toastManager } from "@/lib/toast";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import type { input } from "zod";
import { createPaymentIntentSchema } from "../-schema";
import type { CreatePaymentIntentFormValues } from "../-schema";

export function useCreatePaymentIntent() {
  type FormInputValues = input<typeof createPaymentIntentSchema>;

  const defaultValues: FormInputValues = {
    pricingAmount: null,
    pricingCurrency: "",
  };

  const mutation = useMutation({
    mutationFn: createPaymentIntent,
    onSuccess(data) {
      const checkoutUrl = getSafeCheckoutUrl(data.checkout_url);
      if (!checkoutUrl) {
        toastManager.add({
          title: "Invalid checkout URL returned by server",
          type: "error",
        });
        return;
      }
      window.location.assign(checkoutUrl);
    },
  });

  const form = useForm<
    FormInputValues,
    unknown,
    CreatePaymentIntentFormValues
  >({
    defaultValues,
    resolver: zodResolver(createPaymentIntentSchema),
    disabled: mutation.isPending,
  });

  const onSubmit = form.handleSubmit((data) =>
    mutation.mutate({
      pricing_amount: data.pricingAmount,
      pricing_currency: data.pricingCurrency,
    }),
  );

  return {
    onSubmit,
    form,
    isPending: mutation.isPending,
  };
}
