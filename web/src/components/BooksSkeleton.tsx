import { useT } from "../api";
import { Skeleton } from "./ui/skeleton";

// Share the real card layout so breakpoints and the user's view stay in sync.
export function BooksSkeleton({
  view = "grid",
  preview = false,
}: {
  view?: string;
  preview?: boolean;
}) {
  const t = useT();
  return (
    <div
      className={`books ${view}${preview ? " preview" : ""}`}
      role="status"
      aria-busy="true"
      aria-label={t("Loading books", "正在加载图书")}
    >
      {Array.from({ length: preview ? 6 : 12 }, (_, i) => (
        <div className="book-card book-placeholder" aria-hidden="true" key={i}>
          <div className="book-open-btn">
            <div className="cover">
              <Skeleton className="cover-placeholder" />
            </div>
            <div className="caption">
              <Skeleton className={i % 3 === 1 ? "w-3/5" : "w-4/5"} />
              <Skeleton className={i % 3 === 1 ? "w-2/5" : "w-1/2"} />
              <Skeleton className="w-1/3" />
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
