import type { FiatCurrency } from "@/lib/currencies";
import { Avatar } from "@/-ui/avatar";
import { Select } from "@/-ui/select";
import { Text } from "@/-ui/text";

export interface FiatCurrencySelectItemProps {
  item: FiatCurrency;
}

export function FiatCurrencySelectItem({ item }: FiatCurrencySelectItemProps) {
  return (
    <Select.Item value={item.code}>
      <Select.ItemText className="flex items-center gap-2">
        <Avatar size="sm">
          <img
            src={item.logoUrl}
            alt=""
            className="size-full object-cover"
          />
        </Avatar>
        <div>
          <Text>{item.code}</Text>
          <Text
            variant="caption"
            className="text-foreground-secondary"
          >
            {item.name}
          </Text>
        </div>
      </Select.ItemText>
      <Select.ItemIndicator className="shrink-0" />
    </Select.Item>
  );
}
