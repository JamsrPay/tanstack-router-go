import { envConfig } from "@/env";

export interface CryptoAsset {
  id: string;
  symbol: string;
  name: string;
  logo: string;
}

export interface CreatePaymentIntentPayload {
  pricing_amount: string;
  pricing_currency: string;
}

export interface CreatePaymentIntentResponse {
  id: string;
  checkout_url: string;
}

interface ApiErrorBody {
  error?: string;
}

const API_BASE_URL = envConfig.VITE_API_URL.replace(/\/$/, "");

async function parseErrorMessage(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as ApiErrorBody;
    if (typeof body.error === "string" && body.error.trim().length > 0) {
      return body.error;
    }
  } catch {
    // Non-JSON error response
  }
  return `Request failed (${response.status})`;
}

export async function fetchCryptoAssets(): Promise<CryptoAsset[]> {
  const response = await fetch(`${API_BASE_URL}/api/assets`);
  if (!response.ok) {
    throw new Error(await parseErrorMessage(response));
  }
  const data = (await response.json()) as { assets?: CryptoAsset[] };
  return data.assets ?? [];
}

export async function createPaymentIntent(
  payload: CreatePaymentIntentPayload,
): Promise<CreatePaymentIntentResponse> {
  const response = await fetch(`${API_BASE_URL}/api/payments`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!response.ok) {
    throw new Error(await parseErrorMessage(response));
  }
  return (await response.json()) as CreatePaymentIntentResponse;
}

export function getSafeCheckoutUrl(rawUrl: string): string | null {
  try {
    const parsed = new URL(rawUrl);
    if (parsed.protocol === "https:" || parsed.protocol === "http:") {
      return parsed.toString();
    }
    return null;
  } catch {
    return null;
  }
}

function toBase64Unicode(str: string): string {
  return btoa(
    new TextEncoder()
      .encode(str)
      .reduce((data, byte) => data + String.fromCharCode(byte), ""),
  );
}

export function svgToDataUrl(svgString: string): string {
  return `data:image/svg+xml;base64,${toBase64Unicode(svgString)}`;
}
