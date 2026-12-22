import { useEffect, useRef, useState } from "react";
import { Clipboard } from "@wailsio/runtime";
import type { Flow } from "../flow";
import { useT } from "../i18n";
import { Icon, Spinner } from "../components/Icon";
import { Banner, ExternalLink, SpotifyAttribution } from "../components/ui";

/** Connect asks for one service's browser login and waits for it, with a
 * way out when the browser does not come up. */
export function Connect({ flow, provider }: { flow: Flow; provider: "spotify" | "youtube" }) {
  const { t } = useT();
  const [lastCopy, setLastCopy] = useState<{ url: string; ok: boolean } | null>(null);
  const resetTimer = useRef<number>(undefined);
  useEffect(() => () => window.clearTimeout(resetTimer.current), []);
  const waiting = flow.busy === provider;
  const loginURL = flow.login?.provider === provider ? flow.login.url : null;
  const copy = lastCopy?.url === loginURL ? lastCopy : null; // a new login gets a fresh button
  const isSpotify = provider === "spotify";

  const copyLink = async () => {
    if (!loginURL) return;
    window.clearTimeout(resetTimer.current);
    try {
      await Clipboard.SetText(loginURL);
      setLastCopy({ url: loginURL, ok: true });
      resetTimer.current = window.setTimeout(() => setLastCopy(null), 2000);
    } catch {
      // Wails 3.1.0 does not report the OS clipboard's own failures, only
      // its runtime's; the "open the login page" link next to it still works.
      setLastCopy({ url: loginURL, ok: false });
    }
  };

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
              {copy && !copy.ok ? (
                <span role="alert">{t("copyFailed")}</span>
              ) : (
                <button type="button" className="btn btn-ghost" onClick={() => void copyLink()}>
                  <Icon name={copy ? "check" : "copy"} />
                  {copy ? t("copied") : t("copyLink")}
                </button>
              )}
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
