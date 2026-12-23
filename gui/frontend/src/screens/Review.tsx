import type { Flow } from "../flow";
import { brandOnScreen, livePlan } from "../flowState";
import { useT } from "../i18n";
import { Spinner } from "../components/Icon";
import { Banner, SkeletonRows, SpotifyAttribution, YouTubeAttribution } from "../components/ui";
import { Working } from "../components/Working";
import { Connect } from "./Connect";
import { Destinations } from "./Destinations";
import { SpotifyPlan, YouTubePlan } from "./Plan";

/** Review is step 2. By default everything here is the YouTube view; the
 * Spotify view swaps the whole region, logo included, so the two brands
 * never share the screen. Writes are only offered from the YouTube view,
 * where the exact changes are listed. */
export function Review({ flow }: { flow: Flow }) {
  const { t } = useT();
  const channel = flow.status?.youtube;

  if (!channel) return <div key="connect" className="page"><Connect flow={flow} provider="youtube" /></div>;

  const plan = livePlan(flow);
  const showSpotify = brandOnScreen(flow) === "spotify";

  return (
    <div key="review" className="page">
      <div className="attribution">
        {showSpotify ? <SpotifyAttribution /> : <YouTubeAttribution channelURL={channel.url} />}
        {!showSpotify && (
          <div className="row small">
            <span className="muted">{t("connectedAs", { name: channel.title })}</span>
            <button type="button" className="btn btn-ghost" onClick={() => void flow.disconnectYouTube()} disabled={flow.busy !== null}>
              {t("disconnect")}
            </button>
          </div>
        )}
      </div>

      <div className="page-head">
        <div>
          <h1>{t(showSpotify ? "songsTitle" : "reviewTitle")}</h1>
          {!showSpotify && <p>{t("channelLine", { channel: channel.title })}</p>}
        </div>
        {plan && flow.busy !== "plan" && <ViewSwitch flow={flow} />}
      </div>
      {/* The search can take minutes and its bars are not live: say when it starts and ends. */}
      <p className="visually-hidden" role="status">
        {flow.busy === "plan" ? t("searching") : plan ? t("searchDone") : ""}
      </p>

      {flow.error && <Banner tone="error">{flow.error}</Banner>}
      <Stage flow={flow} />
    </div>
  );
}

/** Stage is where step 2 stands: destinations, the search or its plan. */
function Stage({ flow }: { flow: Flow }) {
  const { t } = useT();
  const plan = livePlan(flow);
  if (flow.busy === "resolve" || (flow.dests === null && !flow.error)) {
    return (
      <section className="panel" aria-busy>
        <h2 className="panel-head">{t("destinationsTitle")}</h2>
        <SkeletonRows count={flow.selected.length} label={t("loading")} />
      </section>
    );
  }
  if (flow.busy === "plan") return <Searching flow={flow} />;
  if (plan) return brandOnScreen(flow) === "spotify" ? <SpotifyPlan flow={flow} plan={plan} /> : <YouTubePlan flow={flow} plan={plan} />;
  return flow.dests && <Destinations flow={flow} dests={flow.dests} />;
}

function Searching({ flow }: { flow: Flow }) {
  const { t } = useT();
  const playlists = (flow.dests ?? []).map((d) => ({ id: d.sourceId, title: d.target?.title ?? d.sourceName }));
  return (
    <div className="stack enter">
      <Working flow={flow} kind="search" playlists={playlists} heading={<h2 className="panel-head row"><Spinner />{t("searching")}</h2>} />
    </div>
  );
}

/** ViewSwitch shows the plan as YouTube videos or as Spotify songs. */
function ViewSwitch({ flow }: { flow: Flow }) {
  const { t } = useT();
  const shown = brandOnScreen(flow);
  return (
    <div className="row">
      <span className="label">{t("showOn")}</span>
      <div className="segmented" role="group" aria-label={t("showOn")}>
        <button type="button" aria-pressed={shown === "youtube"} onClick={() => flow.setPlanView("youtube")}>{t("showYouTube")}</button>
        <button type="button" aria-pressed={shown === "spotify"} onClick={() => flow.setPlanView("spotify")}>{t("showSpotify")}</button>
      </div>
    </div>
  );
}
