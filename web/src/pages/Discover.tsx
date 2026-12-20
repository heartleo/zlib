import { CollectionError } from "../components/CollectionError";
import { useBookSelection } from "../lib/useBookSelection";
import { Illustration } from "@/components/Illustration";
import { BooksSkeleton } from "../components/BooksSkeleton";

import { useLayoutEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  ArrowRight,
  ChevronLeft,
  ChevronRight,
  History,
  Search,
} from "lucide-react";
import {
  isBookFavorited,
  pushRecentSearch,
  readRecentSearches,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Feed,
  type Profile,
  type Settings,
} from "../api";
import { Artwork } from "../components/Artwork";
import { BookCard } from "../components/BookCard";
import { BookDetailModal } from "../components/BookDetailModal";
import { Button } from "../components/ui/button";

function greetingKey(): ["morning" | "afternoon" | "evening", string, string] {
  const h = new Date().getHours();
  if (h < 12) return ["morning", "Good morning", "早上好"];
  if (h < 18) return ["afternoon", "Good afternoon", "下午好"];
  return ["evening", "Good evening", "晚上好"];
}

function ShelfRow({
  feed,
  title,
  s,
  onOpen,
}: {
  feed: "popular" | "recommended";
  title: string;
  s: Settings;
  onOpen: (b: Book) => void;
}) {
  const t = useT();
  const query = useAPI<Feed>("books/" + feed + "?page=1");
  const favIDs = useFavoriteIDs(s.signedIn);
  const data = query.data;
  const row = useRef<HTMLDivElement>(null);
  const [back, setBack] = useState(false);
  const [forward, setForward] = useState(false);
  useLayoutEffect(() => {
    const shelf = row.current;
    if (!shelf) {
      setBack(false);
      setForward(false);
      return;
    }
    function measure() {
      if (!shelf) return;
      setBack(shelf.scrollLeft > 2);
      setForward(shelf.scrollLeft < shelf.scrollWidth - shelf.clientWidth - 2);
    }
    const observer = new ResizeObserver(measure);
    observer.observe(shelf);
    shelf.addEventListener("scroll", measure, { passive: true });
    measure();
    return () => {
      observer.disconnect();
      shelf.removeEventListener("scroll", measure);
    };
  }, [data, query.isError]);

  function slide(direction: number) {
    const shelf = row.current;
    if (!shelf) return;
    shelf.scrollBy({
      left: direction * shelf.clientWidth,
      behavior: matchMedia("(prefers-reduced-motion: reduce)").matches
        ? "instant"
        : "smooth",
    });
  }

  return (
    <section className="collection">
      <div className="section-head">
        <h2>{title}</h2>
        <div className="shelf-tools">
          {(back || forward) && (
            <div className="shelf-steps">
              <Button
                type="button"
                variant="ghost"
                size="icon"
                disabled={!back}
                onClick={() => slide(-1)}
                aria-controls={feed}
                aria-label={t("Previous books in " + title, title + "上一组")}
              >
                <ChevronLeft size={18} aria-hidden="true" />
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                disabled={!forward}
                onClick={() => slide(1)}
                aria-controls={feed}
                aria-label={t("Next books in " + title, title + "下一组")}
              >
                <ChevronRight size={18} aria-hidden="true" />
              </Button>
            </div>
          )}
          <Link
            className="more"
            aria-label={t("See all: " + title, "查看全部" + title)}
            to={"/" + feed}
          >
            {t("See all", "查看全部")}
            <ArrowRight size={15} aria-hidden="true" />
          </Link>
        </div>
      </div>
      {query.isLoading ? (
        <BooksSkeleton preview />
      ) : query.error ? (
        <CollectionError
          error={query.error}
          retry={() => query.refetch()}
          compact
        />
      ) : !data?.books.length ? (
        <div className="empty">
          <Illustration name="books" />
          <p>{t("No books found", "暂无图书")}</p>
        </div>
      ) : (
        <div className="books grid preview" id={feed} ref={row}>
          {data.books.slice(0, 12).map((b, i) => (
            <BookCard
              key={b.id + i}
              book={b}
              view="grid"
              favorited={isBookFavorited(b.id, favIDs.data, false)}
              onOpen={onOpen}
            />
          ))}
        </div>
      )}
    </section>
  );
}

export function Discover({ s, profile }: { s: Settings; profile?: Profile }) {
  const t = useT();
  const nav = useNavigate();

  const [selected, setSelected] = useBookSelection();
  const [q, setQ] = useState("");
  const recent = readRecentSearches().slice(0, 4);
  const [, greetEn, greetZh] = greetingKey();

  function submitSearch(e: FormEvent) {
    e.preventDefault();
    const clean = q.trim();
    if (!clean) {
      nav("/search");
      return;
    }
    pushRecentSearch(clean);
    nav("/search?q=" + encodeURIComponent(clean));
  }

  return (
    <>
      <section className="discovery">
        <Artwork />
        <div className="discovery-copy">
          <h1 title={profile?.name}>
            {t(greetEn, greetZh)}
            {profile?.name && (
              <span>
                {t(", ", "，")}
                {profile.name}
              </span>
            )}
          </h1>
          <form role="search" onSubmit={submitSearch}>
            <Search size={21} aria-hidden="true" />
            <input
              type="search"
              name="q"
              autoComplete="off"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={t("Title, author, or ISBN…", "书名、作者或 ISBN…")}
              aria-label={t("Search books", "搜索图书")}
            />
            <Button type="submit">{t("Search", "搜索")}</Button>
          </form>
          {recent.length > 0 && (
            <div className="discovery-links">
              <History aria-hidden="true" size={15} />
              {recent.map((term) => (
                <Link key={term} to={"/search?q=" + encodeURIComponent(term)}>
                  {term}
                </Link>
              ))}
            </div>
          )}
        </div>
      </section>
      <ShelfRow
        feed="popular"
        title={t("Popular now", "热门图书")}
        s={s}
        onOpen={setSelected}
      />
      <ShelfRow
        feed="recommended"
        title={t("Picked for you", "为你推荐")}
        s={s}
        onOpen={setSelected}
      />

      {selected && (
        <BookDetailModal
          book={selected}
          s={s}
          saved={false}
          close={() => setSelected(undefined)}
        />
      )}
    </>
  );
}
