import type { CryptoAsset } from "@/lib/api";
import { svgToDataUrl } from "@/lib/api";
import { Avatar } from "@/-ui/avatar";
import { Select } from "@/-ui/select";
import { Text } from "@/-ui/text";

export interface CryptoCurrencySelectItemProps {
  item: CryptoAsset;
}

export function CryptoCurrencySelectItem({
  item,
}: CryptoCurrencySelectItemProps) {
  return (
    <Select.Item value={item.id}>
      <Select.ItemText className="flex items-center gap-2">
        <Avatar size="sm">
          <img
            src={svgToDataUrl(item.logo)}
            alt=""
            className="size-full object-contain"
          />
        </Avatar>
        <div>
          <Text>{item.symbol}</Text>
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
