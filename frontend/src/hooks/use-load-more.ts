import { useEffect, useState } from "react";
import { toast } from "~/components/toast";
import type { Page } from "~/lib/api";

/**
 * Cursor pagination for "Load more" tables. Starts from the first page the
 * route loaded and appends further pages. Resets when the route reloads.
 */
export function useLoadMore<T>(first: Page<T>, fetchPage: (cursor: string) => Promise<Page<T>>, noun: string) {
  const [items, setItems] = useState(first.items);
  const [cursor, setCursor] = useState(first.next_cursor);
  const [loading, setLoading] = useState(false);
  const [announcement, setAnnouncement] = useState("");

  useEffect(() => {
    setItems(first.items);
    setCursor(first.next_cursor);
    setAnnouncement("");
  }, [first]);

  async function loadMore() {
    if (!cursor || loading) return;
    setLoading(true);
    try {
      const next = await fetchPage(cursor);
      setItems((prev) => [...prev, ...next.items]);
      setCursor(next.next_cursor);
      setAnnouncement(`${next.items.length} more ${noun} loaded.`);
    } catch (e) {
      toast.error(e instanceof Error ? e.message : `Could not load more ${noun}.`);
    } finally {
      setLoading(false);
    }
  }

  return { items, hasMore: cursor !== null, loading, loadMore, announcement };
}
