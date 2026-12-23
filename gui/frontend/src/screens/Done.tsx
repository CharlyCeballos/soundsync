import type { Flow } from "../flow";
import { useT, type Lang, type Translate } from "../i18n";
import type { Key } from "../i18n/en";
import { Icon, Spinner } from "../components/Icon";
import { ActionBar, Banner, ExternalLink, YouTubeAttribution } from "../components/ui";
import { VideoTable, videosOf } from "../components/tables";
import { Working } from "../components/Working";
import type { Models } from "../api";

/** Done is step 3, a YouTube view: the write as it happens, then what
 * changed, the report on demand and the way to copy more. */
export function Done({ flow }: { flow: Flow }) {
  const channel = flow.status?.youtube;
  return (
    <div className="page">
      {channel && (
        <div className="attribution">
          <YouTubeAttribution channelURL={channel.url} />
        </div>
      )}
      {flow.busy === "write" ? (
        <Writing flow={flow} />
      ) : flow.result ? (
        <Result flow={flow} result={flow.result} />
      ) : (
        <>
          {flow.error && <Banner tone="error">{flow.error}</Banner>}
          <ActionBar><CopyMore flow={flow} /></ActionBar>
        </>
      )}
    </div>
  );
}

function Writing({ flow }: { flow: Flow }) {
  const { t } = useT();
  const playlists = (flow.plan?.playlists ?? []).filter((p) => p.hasWrites).map((p) => ({ id: p.sourceId, title: p.target.title }));
  return (
    <div className="stack enter">
      <Headline state="working" title={t("writingTitle")} />
      <Working flow={flow} kind="write" playlists={playlists} />
    </div>
  );
}

/** Headline is the outcome at a glance: a ring that turns while it writes
 * and becomes a check, or a stop, when it ends. */
function Headline({ state, title, note }: { state: "working" | "done" | "stopped"; title: string; note?: string }) {
  return (
    <div className="headline">
      <span className={`headline-mark ${state}`}>
        {state === "working" ? <Spinner /> : <Icon name={state === "done" ? "check" : "stop"} />}
      </span>
      <div>
        <h1>{title}</h1>
        {note && <p>{note}</p>}
      </div>
    </div>
  );
}

function Result({ flow, result }: { flow: Flow; result: Models.RunView }) {
  const { t, lang } = useT();
  const playlists = result.playlists ?? [];
  const stopped = result.cancelled || !!result.error;
  return (
    <div className="stack enter">
      {stopped
        ? <Headline state="stopped" title={t("doneStoppedTitle")} note={t("doneStoppedNote")} />
        : <Headline state="done" title={t("doneTitle")} note={changesMade(t, lang, result)} />}
      {result.error && <Banner tone="error">{result.error}</Banner>}

      <ul className="stack">
        {playlists.map((p) => <PlaylistResult key={p.sourceId} playlist={p} run={result} />)}
      </ul>

      <Report flow={flow} />

      <ActionBar note={<span className="num">{t("quotaUsed", { units: result.unitsUsed, perDay: result.unitsPerDay, searches: result.searchesUsed, searchesPerDay: result.searchesPerDay })}</span>}>
        <CopyMore flow={flow} />
      </ActionBar>
    </div>
  );
}

/** changesMade puts the whole run in one sentence; nothing if no video moved. */
function changesMade(t: Translate, lang: Lang, { playlists, channel }: Models.RunView): string | undefined {
  const total = (of: "added" | "removed") => (playlists ?? []).reduce((sum, p) => sum + p[of], 0);
  const changes = [
    { key: "doneAdded", count: total("added") },
    { key: "doneRemoved", count: total("removed") },
  ] as const;
  const parts = changes.filter(({ count }) => count > 0).map(({ key, count }) => t(key, { count }));
  if (parts.length === 0) return undefined;
  return t("doneSummary", { changes: new Intl.ListFormat(lang).format(parts), channel: channel.title });
}

function PlaylistResult({ playlist: p, run }: { playlist: Models.PlaylistRun; run: Models.RunView }) {
  const { t } = useT();
  const videos = videosOf(p);
  const stats: { label: Key; value: number }[] = [
    { label: "statAdded", value: p.added },
    { label: "statFailedAdd", value: p.failedAdd },
    { label: "statPresent", value: p.present },
    { label: "statRemoved", value: p.removed },
    { label: "statKept", value: p.keptYours },
    { label: "statNoMatch", value: p.noMatch },
    { label: "statSkipped", value: p.skipped },
    { label: "statWaiting", value: p.waiting },
  ];
  return (
    <li className="panel">
      <div className="panel-pad stack">
        <div className="row-wrap">
          <h2 className="panel-title item-title">{p.target.title}</h2>
          {p.inSync ? <span className="badge badge-ok"><Icon name="check" />{t("inSync")}</span>
            : p.error || run.cancelled ? <span className="badge badge-warn">{t("stopped")}</span> : null}
          <span className="spacer" />
          {p.ready && p.target.musicUrl && (
            <ExternalLink href={p.target.musicUrl} className="btn btn-secondary">
              {t("openInMusic")}
              <Icon name="external" />
            </ExternalLink>
          )}
        </div>
        <dl className="kv">
          {stats.filter(({ label, value }) => value > 0 || label === "statAdded").map(({ label, value }) => (
            <div key={label}>
              <dt>{t(label)}</dt>
              <dd className="num">{value}</dd>
            </div>
          ))}
        </dl>
        {p.kind === "adopt" && p.ready && <Banner tone="info">{t("adoptedKept")}</Banner>}
        {p.error && !run.error.includes(p.error) && <Banner tone="warn">{p.error}</Banner>}
      </div>
      {p.hasWrites && (
        <details className="disclosure" open={run.playlists?.length === 1 || p.failedAdd > 0}>
          <summary><Icon name="chevronRight" />{t("showVideos", { count: videos.length })}</summary>
          <VideoTable videos={videos} />
        </details>
      )}
    </li>
  );
}

const reportFormats = [
  { format: "csv", label: "reportCSV" },
  { format: "json", label: "reportJSON" },
] as const;

function Report({ flow }: { flow: Flow }) {
  const { t } = useT();
  return (
    <section className="panel panel-pad stack" aria-labelledby="report">
      <div className="report">
        <div className="stack-tight">
          <h2 id="report" className="panel-title">{t("reportTitle")}</h2>
          <p className="small muted">{t("reportBody")}</p>
        </div>
        <div className="row-wrap">
          {reportFormats.map(({ format, label }) => (
            <button key={format} type="button" className="btn btn-secondary" onClick={() => void flow.saveReport(format)} disabled={flow.busy !== null}>
              <Icon name="download" />
              {t(label)}
            </button>
          ))}
        </div>
      </div>
      {flow.savedPath && <Banner tone="ok">{t("reportSaved", { path: flow.savedPath })}</Banner>}
      {flow.error && <Banner tone="error">{flow.error}</Banner>}
    </section>
  );
}

function CopyMore({ flow }: { flow: Flow }) {
  const { t } = useT();
  return (
    <button type="button" className="btn btn-primary btn-lg" onClick={flow.startOver}>
      {t("copyMore")}
      <Icon name="arrowRight" />
    </button>
  );
}
