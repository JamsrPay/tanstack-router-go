import type { PropsWithChildren } from "react";
import { ToastProvider } from "./toast";

export interface AppProviderProps extends PropsWithChildren {}

export function AppProvider({ children }: AppProviderProps) {
  return <ToastProvider>{children}</ToastProvider>;
}
