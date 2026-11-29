import { PageHeader } from "@/components/page-header";
import { EntryTimeline } from "@/components/entry-timeline";
import { ScrollArea } from "@workspace/ui/components/scroll-area";

export const metadata = { title: "Read later" };

export default function ReadLaterPage() {
  return (
    <div className="flex h-full flex-col overflow-hidden">
      <div className="mx-auto w-full max-w-3xl shrink-0">
        <PageHeader title="Read later" />
      </div>
      <ScrollArea className="flex-1 min-h-0">
        <div className="mx-auto w-full max-w-3xl">
          <EntryTimeline
            filter={{ read_later: true, status: "unread" }}
            emptyTitle="Nothing saved for later"
            emptyDescription="Tap the bookmark on an unread article and it will land here to read later."
            emptyAction={null}
            animateExit
          />
        </div>
      </ScrollArea>
    </div>
  );
}
