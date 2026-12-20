import { useIsMutating, useMutation } from "@tanstack/react-query";
import { Heart, LoaderCircle } from "lucide-react";
import { api, client, handle, toast, useT } from "../api";
import { Button } from "./ui/button";

export function FavoriteButton({
  id,
  saved,
  titleId,
  placement,
  disabled,
}: {
  id: string;
  saved: boolean;
  titleId?: string;
  placement: "grid" | "list" | "detail";
  disabled?: boolean;
}) {
  const t = useT();
  const detail = placement === "detail";
  // The same book may appear on multiple shelves and in an open dialog.
  const mutationKey = ["favorite", id];
  const busy = useIsMutating({ mutationKey }) > 0;
  const mutation = useMutation({
    mutationKey,
    mutationFn: (add: boolean) =>
      api("favorite/" + encodeURIComponent(id), { add }),
    onError: handle,
    async onSuccess(_, add) {
      toast(
        add
          ? t("Saved to favorites on this server", "已收藏到此服务器")
          : t("Removed from favorites", "已取消收藏"),
      );
      await Promise.all([
        client.invalidateQueries({ queryKey: ["favorites/ids"] }),
        client.invalidateQueries({
          predicate: (q) => String(q.queryKey[0]).startsWith("books/favorites"),
        }),
      ]);
    },
  });
  const label = saved
    ? t("Remove favorite", "取消收藏")
    : t("Add favorite", "添加收藏");
  return (
    <Button
      type="button"
      disabled={busy || disabled}
      size={detail ? "default" : "icon"}
      variant={detail ? (saved ? "subtle" : "outline") : "ghost"}
      className={
        placement === "grid"
          ? "favorite-action book-fav-btn"
          : "favorite-action"
      }
      aria-pressed={saved}
      aria-busy={busy}
      aria-label={detail ? undefined : label}
      aria-describedby={titleId}
      title={label}
      onClick={() => mutation.mutate(!saved)}
    >
      {busy ? (
        <LoaderCircle className="animate-spin" size={16} aria-hidden="true" />
      ) : (
        <Heart
          aria-hidden="true"
          size={16}
          fill={saved ? "currentColor" : "none"}
        />
      )}
      {detail && (
        <span className="max-[550px]:sr-only">
          {saved ? t("Favorited", "已收藏") : t("Favorite", "收藏")}
        </span>
      )}
    </Button>
  );
}
