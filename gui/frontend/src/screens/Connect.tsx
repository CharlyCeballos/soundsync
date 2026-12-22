import type { Flow } from "../flow";
import { useT } from "../i18n";
import { Icon, Spinner } from "../components/Icon";
import { Banner, CopyButton, ExternalLink, SpotifyAttribution } from "../components/ui";

/** Connect asks for one service's browser login and waits for it, with a
 * way out when the browser does not come up. */
export function Connect({ flow, provider }: { flow: Flow; provider: "spotify" | "youtube" }) {
  const { t } = useT();
  const waiting = flow.busy === provider;
  const loginURL = flow.login?.provider === provider ? flow.login.url : null;
  const isSpotify = provider === "spotify";

  return (
    <div className="center-panel">
      {isSpotify && <SpotifyAttribution />}
      <h2>{t(isSpotify ? "connectSpotifyTitle" : "connectYouTubeTitle")}</h2>
      <p>{t(isSpotify ? "connectSpotifyBody" : "connectYouTubeBody")}</p>

      {waiting ? (
        <div className="waiting" aria-live="polite">
          <div className="row">
            <Spinner />
            <span>{t("waitingLogin")}</span>
          </div>
          {loginURL && (
            <div className="row-wrap small" style={{ justifyContent: "center" }}>
              <span className="muted">{t("browserDidNotOpen")}</span>
              <ExternalLink href={loginURL}>{t("openLoginPage")}</ExternalLink>
              <CopyButton text={loginURL} label={t("copyLink")} failed={t("copyFailed")} />
            </div>
          )}
          <button type="button" className="btn btn-secondary" onClick={flow.cancel}>
            {t("cancel")}
          </button>
        </div>
      ) : (
        <button
          type="button"
          className="btn btn-primary btn-lg"
          onClick={() => void (isSpotify ? flow.connectSpotify() : flow.connectYouTube())}
          disabled={flow.busy !== null}
        >
          {t(isSpotify ? "connectSpotify" : "connectYouTube")}
          <Icon name="external" />
        </button>
      )}
      {flow.error && !waiting && <Banner tone="error">{flow.error}</Banner>}
    </div>
  );
}
