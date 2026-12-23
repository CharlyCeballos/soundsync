import type { Flow } from "../flow";
import { useT, type Translate } from "../i18n";
import { Icon } from "../components/Icon";
import { ActionBar, Banner, ExternalLink } from "../components/ui";
import { privacyShortKey, type Models, type Privacy } from "../api";

/** Destinations says where each playlist goes and asks what only the user
 * knows, before any of today's searches is spent. */
export function Destinations({ flow, dests }: { flow: Flow; dests: Models.DestinationView[] }) {
  const { t } = useT();
  const unanswered = dests.some((d) => d.kind === "choose" && flow.adopt[d.sourceId] === undefined);
  const mayCreate = dests.some((d) => d.kind !== "existing");

  return (
    <div className="stack enter">
      {flow.stoppedNote && <Banner tone="info">{t("stoppedNothingWritten")}</Banner>}
      <section className="panel" aria-labelledby="dest-title">
        <h2 id="dest-title" className="panel-head">{t("destinationsTitle")}</h2>
        <ul>
          {dests.map((d) => (
            <li key={d.sourceId} className="panel-row">
              <div className="row-wrap">
                <span className="item-title" title={d.sourceName}>{d.target?.title ?? d.sourceName}</span>
                {d.kind === "existing" && d.target && (
                  <>
                    <span className="badge">{t("destExisting")}</span>
                    <span className="small muted num">{t("videos", { count: d.target.videos })}</span>
                    <ExternalLink href={d.target.url} className="small">{t("viewOnYouTube")}</ExternalLink>
                  </>
                )}
                {d.kind === "create" && <span className="badge badge-accent">{t("destNew")}</span>}
              </div>
              {d.kind === "choose" && <Choice flow={flow} dest={d} />}
            </li>
          ))}
        </ul>
        {mayCreate && (
          <div className="panel-row panel-field">
            <label className="label" htmlFor="privacy">{t("privacyLabel")}</label>
            <select id="privacy" className="select" value={flow.privacy} onChange={(e) => flow.setPrivacy(e.target.value as Privacy)}>
              <option value="private">{t("privacy_private")}</option>
              <option value="unlisted">{t("privacy_unlisted")}</option>
              <option value="public">{t("privacy_public")}</option>
            </select>
          </div>
        )}
      </section>

      <ActionBar note={unanswered ? t("answerFirst") : searchesNote(t, flow.quota)}>
        <button type="button" className="btn btn-primary btn-lg" disabled={unanswered || flow.busy !== null} onClick={() => void flow.findSongs()}>
          <Icon name="search" />
          {t("findSongs")}
        </button>
      </ActionBar>
    </div>
  );
}

/** searchesNote is what the search spends, against what today still has. */
function searchesNote(t: Translate, quota: Models.QuotaView | null): string | undefined {
  if (!quota) return undefined;
  const left = quota.searchesPerDay - quota.searches;
  return left > 0 ? t("findSongsNote", { count: left, perDay: quota.searchesPerDay }) : t("noSearchesNote");
}

/** Choice asks which same-title playlist to use (todo 4.4), inline. */
function Choice({ flow, dest }: { flow: Flow; dest: Models.DestinationView }) {
  const { t } = useT();
  const name = `adopt-${dest.sourceId}`;
  const answer = flow.adopt[dest.sourceId];
  return (
    <div className="choice" role="radiogroup" aria-labelledby={`${name}-q`}>
      <p id={`${name}-q`}>{t("destChoose")}</p>
      {(dest.candidates ?? []).map((c) => (
        <label key={c.id}>
          <input type="radio" name={name} checked={answer === c.id} onChange={() => flow.setAdopt(dest.sourceId, c.id)} />
          <span>
            {t("destUse", { title: c.title })}{" "}
            <span className="muted small">({t(privacyShortKey(c.privacy))}, <span className="num">{t("videos", { count: c.videos })}</span>)</span>{" "}
            <ExternalLink href={c.url} className="small">{t("viewOnYouTube")}</ExternalLink>
          </span>
        </label>
      ))}
      <label>
        <input type="radio" name={name} checked={answer === ""} onChange={() => flow.setAdopt(dest.sourceId, "")} />
        <span>{t("destCreateNew")}</span>
      </label>
      <p className="small muted">{t("destChooseHelp")}</p>
    </div>
  );
}
