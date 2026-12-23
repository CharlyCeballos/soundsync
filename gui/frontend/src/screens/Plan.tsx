import type { Flow } from "../flow";
import { useT, type Translate } from "../i18n";
import { Icon, type IconName } from "../components/Icon";
import { ActionBar, Banner, ExternalLink } from "../components/ui";
import { SongTable, VideoTable, videosOf } from "../components/tables";
import { privacyShortKey, type Models } from "../api";

type PlanProps = { flow: Flow; plan: Models.RunView };

/** YouTubePlan lists the exact changes; only from here can they be written. */
export function YouTubePlan({ flow, plan }: PlanProps) {
  const { t } = useT();
  const playlists = plan.playlists ?? [];
  return (
    <div className="stack enter">
      {plan.searchesExhausted && <Banner tone="warn">{t(plan.changing > 0 ? "exhaustedNote" : "noSearchesNote")}</Banner>}
      {plan.searchStopped && <Banner tone="warn">{t("searchStoppedNote")}</Banner>}
      {plan.error && <Banner tone="error">{plan.error}</Banner>}

      <section className="panel" aria-labelledby="changes">
        <h2 id="changes" className="panel-head">{t("changesTitle", { channel: plan.channel.title })}</h2>
        <ul>
          {playlists.map((p) => <Changes key={p.sourceId} playlist={p} plan={plan} privacy={flow.privacy} />)}
        </ul>
        {plan.units > 0 && <p className="panel-row small muted num">{t("cost", { units: plan.units, perDay: plan.unitsPerDay, used: plan.unitsUsed })}</p>}
      </section>

      {playlists.map((p) => (
        <section key={p.sourceId} className="panel" aria-label={p.target.title}>
          <h3 className="panel-head">{p.target.title}</h3>
          <VideoTable videos={videosOf(p)} />
        </section>
      ))}

      <NextAction flow={flow} plan={plan} />
    </div>
  );
}

/** Changes is what the plan does to one playlist, and what it leaves out. */
function Changes({ playlist: p, plan, privacy }: { playlist: Models.PlaylistRun; plan: Models.RunView; privacy: string }) {
  const { t } = useT();
  const actions = actionsOf(t, p, privacy);
  const upToDate = actions.length === 0 && p.waiting === 0 && !p.error;
  return (
    <li className="panel-row">
      <div className="row-wrap">
        <span className="item-title">{p.target.title}</span>
        {upToDate && <span className="badge badge-ok"><Icon name="check" />{t("upToDate")}</span>}
      </div>
      {actions.length > 0 && (
        <ul className="actions">
          {actions.map(({ icon, text }) => <li key={text} className={icon}><Icon name={icon} />{text}</li>)}
        </ul>
      )}
      {/* The banner above gives the reason: no searches left, or one that failed. */}
      {p.waiting > 0 && <Banner tone="warn">{t("waitingNote", { count: p.waiting })}</Banner>}
      {p.leftOut > 0 && <Banner tone="warn">{t("leftOutNote", { count: p.leftOut })}</Banner>}
      {p.error && !plan.error.includes(p.error) && <Banner tone="warn">{p.error}</Banner>}
    </li>
  );
}

function actionsOf(t: Translate, p: Models.PlaylistRun, privacy: string): { icon: IconName; text: string }[] {
  const out: { icon: IconName; text: string }[] = [];
  if (p.kind === "create") out.push({ icon: "plus", text: t("actionCreate", { title: p.target.title, privacy: t(privacyShortKey(privacy)) }) });
  if (p.kind === "adopt") out.push({ icon: "check", text: t("actionAdopt", { title: p.target.title }) });
  if (p.add > 0) out.push({ icon: "plus", text: t("actionAdd", { count: p.add }) });
  if (p.remove > 0) out.push({ icon: "minus", text: t("actionRemove", { count: p.remove }) });
  return out;
}

/** NextAction is the one way forward the plan allows: search again after an
 * error, write the changes, or copy others when there are none. */
function NextAction({ flow, plan }: PlanProps) {
  const { t } = useT();
  const back = <button type="button" className="btn btn-secondary btn-lg" onClick={() => flow.goTo(1)}>{t("back")}</button>;
  if (plan.error) {
    return (
      <ActionBar>
        {back}
        <button type="button" className="btn btn-primary btn-lg" onClick={() => void flow.findSongs()} disabled={flow.busy !== null}>
          <Icon name="search" />
          {t("findSongs")}
        </button>
      </ActionBar>
    );
  }
  if (plan.changing === 0) {
    const waiting = (plan.playlists ?? []).some((p) => p.waiting > 0);
    return (
      <ActionBar note={<strong>{t(waiting ? "nothingYet" : "nothingToWrite")}</strong>}>
        <button type="button" className="btn btn-primary btn-lg" onClick={flow.startOver}>{t("copyMore")}</button>
      </ActionBar>
    );
  }
  return (
    <ActionBar note={t("consentNote")}>
      {back}
      <button type="button" className="btn btn-primary btn-lg" onClick={() => void flow.write()} disabled={flow.busy !== null}>
        {t("writeToYouTube")}
      </button>
    </ActionBar>
  );
}

/** SpotifyPlan is the Spotify view of the plan: each song and what will
 * happen to it, linked back to Spotify, with no YouTube content. */
export function SpotifyPlan({ flow, plan }: PlanProps) {
  const { t } = useT();
  return (
    <div className="stack enter">
      {(plan.playlists ?? []).map((p) => (
        <section key={p.sourceId} className="panel" aria-label={p.sourceName}>
          <div className="panel-head row">
            <h2 className="panel-title item-title" title={p.sourceName}>{p.sourceName}</h2>
            <span className="spacer" />
            <ExternalLink href={p.sourceUrl} className="open-spotify" label={t("openSpotifyAria", { name: p.sourceName })}>{t("openSpotify")}</ExternalLink>
          </div>
          <SongTable playlist={p} />
        </section>
      ))}
      <ActionBar note={t("writeFromYouTube")}>
        <button type="button" className="btn btn-primary btn-lg" onClick={() => flow.setPlanView("youtube")} disabled={flow.busy !== null}>
          {t("goToYouTubeView")}
        </button>
      </ActionBar>
    </div>
  );
}
