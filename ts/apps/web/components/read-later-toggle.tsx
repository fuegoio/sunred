"use client";

import { useState, useOptimistic, startTransition } from "react";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { toast } from "sonner";
import { Bookmark } from "lucide-react";
import { motion, useAnimationControls } from "motion/react";
import { Button } from "@workspace/ui/components/button";
import { getClient, toggleEntryReadLater } from "@/lib/sunred";
import { getApiErrorMessage } from "@/lib/errors";
import { cn } from "@workspace/ui/lib/utils";
import type { Entry } from "@/lib/types";

/**
 * Toggles the local-only read-later flag on an entry. Optimistically flips the
 * bookmark immediately and rolls back on error. Unlike the star there is no
 * relay-aggregated count, so the entries cache is invalidated right after the
 * mutation — filtered views (Read later) then drop/add the row on the next
 * refetch, which is what animates it out with `animateExit`.
 *
 * Plays a scale-pop via framer-motion on every toggle for tactile feedback.
 */
export function ReadLaterToggle({
  entryId,
  readLater: readLaterProp,
  size = "icon-sm",
  className,
}: {
  entryId: number;
  readLater: boolean;
  size?: "icon-xs" | "icon-sm" | "icon";
  className?: string;
}) {
  const queryClient = useQueryClient();
  const [readLater, setOptimistic] = useOptimistic(readLaterProp);
  const [pending, setPending] = useState(false);
  const controls = useAnimationControls();

  async function handleToggle() {
    const next = !readLater;
    void controls.start({ scale: [1, 0.72, 1.22, 1], transition: { duration: 0.2, ease: "easeOut" } });
    startTransition(() => {
      setOptimistic(next);
      setPending(true);
    });
    queryClient.setQueriesData<InfiniteData<Entry[]>>({ queryKey: ["entries"] }, (data) => {
      if (!data?.pages) return data;
      return {
        ...data,
        pages: data.pages.map((page) =>
          page.map((e) => (e.id === entryId ? { ...e, read_later: next } : e)),
        ),
      };
    });
    try {
      const { error } = await toggleEntryReadLater({
        client: await getClient(),
        path: { entryId },
        body: { read_later: next },
      });
      if (error) throw error;
      await queryClient.invalidateQueries({ queryKey: ["entries"] });
    } catch (err) {
      queryClient.setQueriesData<InfiniteData<Entry[]>>({ queryKey: ["entries"] }, (data) => {
        if (!data?.pages) return data;
        return {
          ...data,
          pages: data.pages.map((page) =>
            page.map((e) => (e.id === entryId ? { ...e, read_later: readLaterProp } : e)),
          ),
        };
      });
      toast.error(getApiErrorMessage(err, "Could not update entry"));
    } finally {
      setPending(false);
    }
  }

  return (
    <Button
      variant="ghost"
      size={size}
      aria-label={readLater ? "Remove from read later" : "Save for later"}
      aria-pressed={readLater}
      disabled={pending}
      onClick={(e) => {
        e.preventDefault();
        e.stopPropagation();
        handleToggle();
      }}
      className={cn(className)}
    >
      <motion.span animate={controls} className="flex">
        <Bookmark
          className={cn(
            "transition-[color,fill] duration-200",
            readLater ? "fill-primary text-primary" : "text-muted-foreground",
          )}
        />
      </motion.span>
    </Button>
  );
}
