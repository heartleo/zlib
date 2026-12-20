import { LayoutGrid, List } from "lucide-react";
import { ui, useT } from "../api";
import { ToggleGroup, ToggleGroupItem } from "./ui/toggle-group";

export function ViewSwitch() {
  const view = ui((state) => state.view);
  const t = useT();
  return (
    <ToggleGroup
      type="single"
      value={view}
      onValueChange={(view) => {
        if (view) ui.setState({ view });
      }}
      className="switch"
      aria-label={t("Book layout", "图书布局")}
    >
      <ToggleGroupItem value="grid" aria-label={t("Grid view", "网格视图")}>
        <LayoutGrid size={17} aria-hidden="true" />
      </ToggleGroupItem>
      <ToggleGroupItem value="list" aria-label={t("List view", "列表视图")}>
        <List size={17} aria-hidden="true" />
      </ToggleGroupItem>
    </ToggleGroup>
  );
}
