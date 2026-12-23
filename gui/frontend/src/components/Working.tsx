import type { ReactNode } from "react";
import type { Flow } from "../flow";
import { useT } from "../i18n";
import type { Key } from "../i18n/en";
import { Icon } from "./Icon";
import { ActionBar } from "./ui";

type Kind = "search" | "write";

// The events each step counts, the words for them and what stopping does.
const kinds: Record<Kind, { steps: string[]; count: Key; stopNote: Key }> = {
  search: { steps: ["search"], count: "progressSongs", stopNote: "stopSearchNote" },
  write: { steps: ["add", "add_failed", "remove"], count: "progressVideos", stopNote: "stopWriteNote" },
};

/** Working is a step under way: a bar per playlist and the way to stop it.
 * No aria-live: it would read every song aloud. The bars are labelled instead. */
export function Working({ flow, kind, playlists, heading }: { flow: Flow; kind: Kind; playlists: { id: string; title: string }[]; heading?: ReactNode }) {
  const { t } = useT();
  const { steps, count, stopNote } = kinds[kind];
  return (
    <>
      <section className="panel">
        {heading}
        <ul>
          {playlists.map(({ id, title }) => {
            const last = flow.progress[id];
            const event = last && steps.includes(last.step) ? last : undefined;
            return (
              <li key={id} className="panel-row">
                <div className="row small">
                  <span className="item-title">{title}</span>
                  <span className="spacer" />
                  {event && <span className="muted num">{t(count, { done: event.done, total: event.total })}</span>}
                </div>
                <progress aria-label={title} max={event?.total || 1} value={event?.done} />
                {kind === "write" && <span className="small muted clip" title={event?.title}>{event?.title ?? "\u00a0"}</span>}
              </li>
            );
          })}
        </ul>
      </section>
      <ActionBar note={t(stopNote)}>
        <button type="button" className="btn btn-secondary btn-lg" onClick={flow.stop}>
          <Icon name="stop" />
          {t("stop")}
        </button>
      </ActionBar>
    </>
  );
}
