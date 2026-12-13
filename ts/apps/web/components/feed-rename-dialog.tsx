"use client";

import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Loader2, Pencil } from "lucide-react";
import { Button } from "@workspace/ui/components/button";
import { Input } from "@workspace/ui/components/input";
import { Label } from "@workspace/ui/components/label";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@workspace/ui/components/dialog";
import { getClient, updateFeed } from "@/lib/sunred";
import { getApiErrorMessage } from "@/lib/errors";
import { subscribeFeedSchema } from "@/lib/schemas";
import type { Feed } from "@/lib/types";

/**
 * Edit button + dialog for a feed. Renders an icon trigger that opens a small
 * dialog pre-filled with the current title and feed URL. On save, patches the
 * changed fields via the API and invalidates the feeds query.
 */
export function FeedRenameDialog({ feed }: { feed: Feed }) {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [title, setTitle] = useState(feed.title);
  const [feedUrl, setFeedUrl] = useState(feed.feed_url);
  const [pending, setPending] = useState(false);

  function handleOpenChange(next: boolean) {
    if (next) {
      setTitle(feed.title);
      setFeedUrl(feed.feed_url);
    }
    setOpen(next);
  }

  const trimmedTitle = title.trim();
  const trimmedUrl = feedUrl.trim();
  const urlValid = subscribeFeedSchema.shape.feed_url.safeParse(trimmedUrl).success;
  const changed = trimmedTitle !== feed.title || trimmedUrl !== feed.feed_url;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!trimmedTitle || !urlValid || !changed) {
      setOpen(false);
      return;
    }
    setPending(true);
    try {
      const body: { title?: string; feed_url?: string } = {};
      if (trimmedTitle !== feed.title) body.title = trimmedTitle;
      if (trimmedUrl !== feed.feed_url) body.feed_url = trimmedUrl;
      const { error } = await updateFeed({
        client: await getClient(),
        path: { feedId: feed.id },
        body,
      });
      if (error) throw error;
      await queryClient.invalidateQueries({ queryKey: ["feeds"] });
      toast.success("Feed updated");
      setOpen(false);
    } catch (err) {
      toast.error(getApiErrorMessage(err, "Could not update feed"));
    } finally {
      setPending(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogTrigger
        render={
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Edit feed"
            className="text-muted-foreground hover:text-foreground"
          >
            <Pencil className="size-3.5" />
          </Button>
        }
      />
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Edit feed</DialogTitle>
          <DialogDescription>Change the display name or the feed URL.</DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="mt-4 flex flex-col gap-3">
          <div className="flex flex-col gap-2">
            <Label htmlFor="feed-title">Name</Label>
            <Input
              id="feed-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Feed name"
              autoFocus
              autoComplete="off"
            />
          </div>
          <div className="flex flex-col gap-2">
            <Label htmlFor="feed-url">Feed URL</Label>
            <Input
              id="feed-url"
              value={feedUrl}
              onChange={(e) => setFeedUrl(e.target.value)}
              placeholder="https://example.com/feed.xml"
              autoComplete="off"
              spellCheck={false}
            />
          </div>
          <DialogFooter>
            <DialogClose
              render={
                <Button variant="ghost" type="button" disabled={pending}>
                  Cancel
                </Button>
              }
            />
            <Button type="submit" disabled={pending || !trimmedTitle || !urlValid || !changed}>
              {pending && <Loader2 className="size-4 animate-spin" />}
              Save
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
