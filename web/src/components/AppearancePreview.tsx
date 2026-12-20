import { language, type Options } from "../api";
import { BookCover } from "./BookCover";

export function AppearancePreview({ options }: { options: Options }) {
  const zh = language(options.Locale);
  const list = options.View === "list";
  const titles = zh
    ? ["沿岸图集", "色彩笔记", "向北"]
    : ["Coastal Atlas", "On Color", "Northbound"];
  return (
    <div
      className="appearance-preview"
      aria-hidden="true"
      lang={zh ? "zh" : "en"}
    >
      <div>
        <small>{zh ? "预览" : "Preview"}</small>
        <strong>
          {list ? (zh ? "列表" : "List view") : zh ? "网格" : "Grid view"}
        </strong>
      </div>
      <div className={list ? "sample-books sample-list" : "sample-books"}>
        {titles.map((name, i) => (
          <div key={i}>
            <BookCover
              book={{ id: String([6, 2, 4][i]), name }}
              showBadge={false}
            />
            {list && <span>{name}</span>}
          </div>
        ))}
      </div>
    </div>
  );
}
