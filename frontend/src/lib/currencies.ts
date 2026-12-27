import cadLogo from "@/assets/fiat/cad.svg";
import chfLogo from "@/assets/fiat/chf.svg";
import eurLogo from "@/assets/fiat/eur.svg";
import gbpLogo from "@/assets/fiat/gbp.svg";
import hkdLogo from "@/assets/fiat/hkd.svg";
import ilsLogo from "@/assets/fiat/ils.svg";
import inrLogo from "@/assets/fiat/inr.svg";
import jpyLogo from "@/assets/fiat/jpy.svg";
import phpLogo from "@/assets/fiat/php.svg";
import usdLogo from "@/assets/fiat/usd.svg";

export interface FiatCurrency {
  code: string;
  name: string;
  logoUrl: string;
}

export const FIAT_CURRENCIES: readonly FiatCurrency[] = [
  { code: "USD", name: "US Dollar", logoUrl: usdLogo },
  { code: "EUR", name: "Euro", logoUrl: eurLogo },
  { code: "GBP", name: "British Pound", logoUrl: gbpLogo },
  { code: "INR", name: "Indian Rupee", logoUrl: inrLogo },
  { code: "CAD", name: "Canadian Dollar", logoUrl: cadLogo },
  { code: "CHF", name: "Swiss Franc", logoUrl: chfLogo },
  { code: "HKD", name: "Hong Kong Dollar", logoUrl: hkdLogo },
  { code: "ILS", name: "Israeli New Shekel", logoUrl: ilsLogo },
  { code: "JPY", name: "Japanese Yen", logoUrl: jpyLogo },
  { code: "PHP", name: "Philippine Peso", logoUrl: phpLogo },
] as const;

export const FIAT_CURRENCY_ITEMS: Record<string, string> = Object.fromEntries(
  FIAT_CURRENCIES.map((item) => [item.code, item.code]),
);
