import { useState } from "react";
import type { Models } from "../api";
import type { Flow } from "../flow";
import { useT } from "../i18n";
import type { Key } from "../i18n/en";
import { Icon } from "../components/Icon";

const stateLabel: Record<string, Key> = { set: "setupStateSet", missing: "setupStateMissing", invalid: "setupStateInvalid" };
const stateTone: Record<string, string> = { set: "badge-ok", missing: "badge-warn", invalid: "badge-danger" };

/** needsHand tells what the form cannot fix: a file that does not parse, or
 * a redirect address changed by hand to one that does not work. */
function needsHand({ found, fields }: Models.ConfigView): boolean {
  return found && (!fields || fields.some((f) => f.name.endsWith("_REDIRECT_URI") && f.state === "invalid"));
}

/** SettingsFile is the other way through setup: the .env in a text editor,
 * and everything Soundsync found in it. */
export function SettingsFile({ flow }: { flow: Flow }) {
  const { t } = useT();
  const [checking, setChecking] = useState(false);
  const config = flow.status!.config;
  // A malformed value needs fixing, not filling in (todo P.4).
  const hasInvalid = config.fields?.some((f) => f.state === "invalid") ?? false;

  const recheck = async () => {
    setChecking(true);
    await flow.refreshStatus();
    setChecking(false);
  };

  return (
    <details className="by-hand" open={needsHand(config)}>
      <summary className="link">{t("setupByHand")}</summary>
      <div className="panel panel-pad stack">
        <p className="small">
          <span className="muted">{t("setupFile")}: </span>
          {config.found ? <span className="code">{config.file}</span> : <span className="muted">{t("setupNoFile")}</span>}
        </p>
        <div className="row-wrap">
          {config.found ? (
            <button type="button" className="btn btn-secondary" onClick={() => void flow.openConfigFile()}>
              <Icon name="file" />
              {t("setupOpenFile")}
            </button>
          ) : (
            <button type="button" className="btn btn-secondary" onClick={() => void flow.createConfig()}>
              <Icon name="file" />
              {t("setupCreate")}
            </button>
          )}
          <button type="button" className="btn btn-ghost" onClick={() => void recheck()} disabled={checking}>
            <Icon name="refresh" />
            {t("setupRecheck")}
          </button>
        </div>
        {config.found && <p className="small muted">{t(hasInvalid ? "setupFixInvalid" : "setupCreated")} {t("setupRecheckHelp")}</p>}

        {config.found && config.fields && (
          <ul className="list" aria-label={t("setupFound")}>
            {config.fields.map((f) => (
              <li key={f.name}>
                <span className="code">{f.name}</span>
                <span className="spacer" />
                <span className={`badge ${stateTone[f.state] ?? ""}`}>{t(stateLabel[f.state] ?? "setupStateInvalid")}</span>
              </li>
            ))}
          </ul>
        )}
        {config.found && (config.problems?.length ?? 0) > 0 && (
          <ul className="small muted stack-tight">
            {config.problems!.map((p) => <li key={p}>{p}</li>)}
          </ul>
        )}
      </div>
    </details>
  );
}
