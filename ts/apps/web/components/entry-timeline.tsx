"use client";

import { useEffect, useRef } from "react";
import Link from "next/link";
import { useInfiniteQuery, type InfiniteData } from "@tanstack/react-query";
import { Rss, Sparkles } from "lucide-react";
import { AnimatePresence, motion } from "motion/react";
import { EntryCard } from "@/components/entry-card";
import { EntryCardSkeleton } from "@/components/entry-card-skeleton";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@workspace/ui/components/empty";
import { getClient, listEntries, listHistory } from "@/lib/sunred";
import { clearReadSession, getReadSessionEntries } from "@/lib/entry-read-session";
import type { Entry } from "@/lib/types";
import { buttonVariants } from "@workspace/ui/components/button";
import type { ReactNode } from "react";
import { cn } from "@workspace/ui/lib/utils";

const EASE = [0.25, 1, 0.5, 1] as const;

export type EntryFilter = {
  feed_id?: number;
  folder_id?: number;
  status?: "unread" | "read" | "removed";
  starred?: boolean;
  read_later?: boolean;
  search?: string;
  source?: "feeds" | "follows";
};

const PAGE_SIZE = 50;

/**
 * Re-insert entries marked read this session back into the fresh unread list,
 * in their original chronological position. Without this, the just-read row
 * would vanish on the next background refetch (30s interval or returning to
 * the tab) instead of staying visible and dimmed until a full page reload.
 */
function mergeSessionRead(fresh: Entry[], filter: EntryFilter): Entry[] {
  const sessionRead = getReadSessionEntries();
  if (sessionRead.length === 0) return fresh;
  const freshIds = new Set(fresh.map((e) => e.id));
  // Only re-insert session-read rows that still match the view's other
  // filters — on the Read later view a just-read row that isn't saved for
  // later must not bleed in from the Unread view's session store.
  const kept = sessionRead.filter(
    (e) => !freshIds.has(e.id) && (!filter.read_later || e.read_later),
  );
  if (kept.length === 0) return fresh;
  return [...fresh, ...kept].sort((a, b) => b.published_at.localeCompare(a.published_at));
}

/**
 * Filtered, paginated entry list with infinite scroll. Each entry carries its
 * source feed (with the user's title override) on `entry.feed`, so cards render
 * the owning feed's favicon + title without a separate feeds lookup.
 *
 * Pass `emptyVariant="celebration"` for the "all caught up" unread empty state —
 * it renders a lighter, warmer state without a subscribe CTA.
 *
 * Pass `animateExit` on filtered views (unread, starred, read later) so entries
 * that leave the filter after a mutation animate out with a height-collapse +
 * fade instead of disappearing instantly.
 */
export function EntryTimeline({
  filter,
  history = false,
  emptyTitle = "Nothing here yet",
  emptyDescription = "Subscribe to feeds and your latest articles will appear here.",
  emptyVariant = "default",
  emptyAction = "default",
  animateExit = false,
}: {
  filter: EntryFilter;
  /**
   * Fetch from the read-history endpoint instead of the entries list:
   * articles you've read, most recently read first, one row per article.
   * `filter` is ignored in this mode.
   */
  history?: boolean;
  emptyTitle?: string;
  emptyDescription?: string;
  emptyVariant?: "default" | "celebration";
  /**
   * CTA rendered in the default empty state. Pass `null` to hide it, or a node
   * to render a custom action. Defaults to a "Subscribe to a feed" link.
   */
  emptyAction?: ReactNode | "default" | null;
  animateExit?: boolean;
}) {
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading, error, refetch } =
    useInfiniteQuery<Entry[], Error, InfiniteData<Entry[]>, ["entries", EntryFilter | { history: true }], number>({
      queryKey: ["entries", history ? { history: true } : filter],
      queryFn: async ({ pageParam }) => {
        const client = await getClient();
        const result = history
          ? await listHistory({ client, query: { limit: PAGE_SIZE, offset: pageParam } })
          : await listEntries({ client, query: { ...filter, limit: PAGE_SIZE, offset: pageParam } });
        if (result.error) throw result.error;
        return (result.data ?? []) as Entry[];
      },
      initialPageParam: 0,
      getNextPageParam: (lastPage, _all, lastParam) =>
        lastPage.length < PAGE_SIZE ? undefined : lastParam + PAGE_SIZE,
      refetchInterval: 30_000,
    });

  const sentinelRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = sentinelRef.current;
    if (!el || !hasNextPage || isFetchingNextPage) return;
    const obs = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) fetchNextPage();
      },
      { rootMargin: "600px" },
    );
    obs.observe(el);
    return () => obs.disconnect();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);

  // The read-temp session is only relevant to the Unread view. When that view
  // unmounts (navigation away) or stops being the unread filter, drop the
  // session so read rows don't bleed into other views.
  useEffect(() => {
    if (filter.status !== "unread") return;
    return () => clearReadSession();
  }, [filter.status]);

  const fresh = data?.pages.flat() ?? [];
  // The Unread view is server-filtered to unread entries, so background
  // refetches (the 30s interval and refetch-on-window-focus) drop any row the
  // user just marked read by clicking its link. Merge those session-read
  // entries back in — dimmed, still actionable — so they stay until a real
  // page reload (which wipes the session store). Other views have no status
  // filter, so read entries are fetched normally and need no merge.
  const entries =
    filter.status === "unread" ? mergeSessionRead(fresh, filter) : fresh;

  if (isLoading) {
    return (
      <div className="divide-y divide-border">
        {Array.from({ length: 8 }).map((_, i) => (
          <EntryCardSkeleton key={i} />
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <div className="p-4">
        <Empty className="border">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <Rss className="size-6 text-primary" />
            </EmptyMedia>
            <EmptyTitle>Couldn&apos;t load entries</EmptyTitle>
            <EmptyDescription>
              Something went wrong fetching your timeline. Try again.
            </EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <button onClick={() => refetch()} className={cn(buttonVariants({ size: "sm" }))}>
              Retry
            </button>
          </EmptyContent>
        </Empty>
      </div>
    );
  }

  if (entries.length === 0) {
    if (emptyVariant === "celebration") {
      return (
        <motion.div
          className="flex flex-col items-center justify-center px-4 py-20 text-center"
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.4, ease: EASE }}
        >
          <motion.div
            className="mb-6 flex size-16 items-center justify-center rounded-full bg-primary/10"
            initial={{ scale: 0.7, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            transition={{ duration: 0.5, ease: EASE, delay: 0.08 }}
          >
            <motion.div
              animate={{ rotate: [0, -8, 8, -4, 4, 0] }}
              transition={{ duration: 0.7, ease: EASE, delay: 0.3 }}
            >
              <Sparkles className="size-7 text-primary" />
            </motion.div>
          </motion.div>
          <motion.h2
            className="font-serif text-xl font-bold tracking-wide text-foreground"
            initial={{ opacity: 0, y: 4 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.35, ease: EASE, delay: 0.15 }}
          >
            {emptyTitle}
          </motion.h2>
          <motion.p
            className="mt-2 max-w-xs text-sm/relaxed text-muted-foreground"
            initial={{ opacity: 0, y: 4 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.35, ease: EASE, delay: 0.22 }}
          >
            {emptyDescription}
          </motion.p>
        </motion.div>
      );
    }

    return (
      <div className="p-4">
        <Empty className="border">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <Rss className="size-6 text-primary" />
            </EmptyMedia>
            <EmptyTitle>{emptyTitle}</EmptyTitle>
            <EmptyDescription>{emptyDescription}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            {emptyAction === null ? null : emptyAction === "default" ? (
              <Link href="/feeds/new" className={cn(buttonVariants({ size: "sm" }))}>
                Subscribe to a feed
              </Link>
            ) : (
              emptyAction
            )}
          </EmptyContent>
        </Empty>
      </div>
    );
  }

  return (
    <div className="divide-y divide-border">
      {/* No `initial={false}`: the first-page entrance is intentional — it
       * drives the staggered fade-in in EntryCard via `staggerIndex`. Disabling
       * it would suppress the entrance for the whole first page; only newly
       * appended pages (infinite scroll) would animate. */}
      <AnimatePresence>
        {entries.map((entry, i) => (
          <EntryCard
            key={entry.id}
            entry={entry}
            feed={entry.feed}
            staggerIndex={i}
            animateExit={animateExit}
            shareId={entry.share_id ?? null}
            history={history}
          />
        ))}
      </AnimatePresence>
      <div ref={sentinelRef} className="h-px" />
      {isFetchingNextPage && (
        <div className="divide-y divide-border">
          {Array.from({ length: 3 }).map((_, i) => (
            <EntryCardSkeleton key={i} />
          ))}
        </div>
      )}
    </div>
  );
}
