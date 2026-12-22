import { useState, type FormEvent, type ReactNode } from "react";
import type { Flow } from "../flow";
import { useT } from "../i18n";
import type { Key } from "../i18n/en";
import { Icon, Spinner } from "../components/Icon";
import { CopyButton, ExternalLink } from "../components/ui";
import { SettingsFile } from "./SettingsFile";
import { useCredentials, type CredentialName, type CredentialsForm } from "./useCredentials";

const SPOTIFY_DASHBOARD = "https://developer.spotify.com/dashboard";
const GOOGLE_CLOUD = "https://console.cloud.google.com/apis/library/youtube.googleapis.com";
const GOOGLE_CLIENTS = "https://console.cloud.google.com/auth/clients";
// The headings of docs/setup.md, as GitHub links them.
const SPOTIFY_GUIDE = "#1-spotify-app";
const GOOGLE_GUIDE = "#2-google-cloud-project--youtube-data-api";

const labels: Record<CredentialName, Key> = {
  spotifyClientId: "spotifyClientId",
  googleClientId: "googleClientId",
  googleClientSecret: "googleClientSecret",
};
const invalidHelp: Record<CredentialName, Key> = {
  spotifyClientId: "invalidSpotifyClientId",
  googleClientId: "invalidGoogleClientId",
  googleClientSecret: "invalidGoogleClientSecret",
};

/** Setup is the first gate: the user's own OAuth clients, typed or imported
 * here and kept in their .env. */
export function Setup({ flow }: { flow: Flow }) {
  const { t, lang } = useT();
  const form = useCredentials(flow);
  const { config, links } = flow.status!;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (form.canSave) void form.save();
  };
  const missing = new Intl.ListFormat(lang).format(form.missing.map((name) => t(labels[name])));

  return (
    <div className="page">
      <div className="page-head">
        <h1>{t("setupTitle")}</h1>
        <p>{t("setupLead")}</p>
      </div>

      <form onSubmit={submit} noValidate>
        <div className="panel">
          <Client title={t("setupSpotify")} what={t("setupSpotifyWhat")} guide={links.setupGuide + SPOTIFY_GUIDE} ready={form.saved("spotifyClientId") === "set"}>
            <li>
              <div className="stack">
                <h3>{t("setupSpotifyCreate")}</h3>
                <div className="copy-line">
                  <code className="path">{config.spotifyRedirect}</code>
                  <CopyButton text={config.spotifyRedirect} label={t("copy")} failed={t("copyByHand")} />
                </div>
                <div>
                  <ExternalLink href={SPOTIFY_DASHBOARD} className="btn btn-secondary">{t("setupSpotifyOpen")}<Icon name="external" /></ExternalLink>
                </div>
              </div>
            </li>
            <li>
              <div className="stack">
                <h3>{t("setupSpotifyPaste")}</h3>
                <CredentialField form={form} name="spotifyClientId" help={t("setupSpotifyNoSecret")} />
              </div>
            </li>
          </Client>

          <Client title={t("setupGoogle")} what={t("setupGoogleWhat")} guide={links.setupGuide + GOOGLE_GUIDE}
            ready={form.saved("googleClientId") === "set" && form.saved("googleClientSecret") === "set"}>
            <li>
              <div className="stack">
                <h3>{t("setupGoogleProject")}</h3>
                <div>
                  <ExternalLink href={GOOGLE_CLOUD} className="btn btn-secondary">{t("setupGoogleOpen")}<Icon name="external" /></ExternalLink>
                </div>
              </div>
            </li>
            <li>
              <div className="stack">
                <h3>{t("setupGoogleCreate")}</h3>
                <div>
                  <ExternalLink href={GOOGLE_CLIENTS} className="btn btn-secondary">{t("setupGoogleClients")}<Icon name="external" /></ExternalLink>
                </div>
              </div>
            </li>
            <li>
              <div className="stack">
                <h3>{t("setupGoogleImport")}</h3>
                <div>
                  <button type="button" className="btn btn-secondary" onClick={() => void form.importGoogle()} disabled={form.pending !== null} aria-busy={form.pending === "import"}>
                    {form.pending === "import" ? <Spinner /> : <Icon name="file" />}
                    {t("setupImport")}
                  </button>
                </div>
                <p className="small muted">{t("setupImportOr")}</p>
                <CredentialField form={form} name="googleClientId" />
                <CredentialField form={form} name="googleClientSecret" secret />
              </div>
            </li>
          </Client>
        </div>

        <SettingsFile flow={flow} />

        <div className="actionbar">
          {flow.error
            ? <p className="bar-error multiline" role="alert"><Icon name="alert" />{flow.error}</p>
            : <p className="muted" role="status">{t(form.missing.length > 0 ? "setupStillMissing" : "setupNothingMissing", { list: missing })}</p>}
          <span className="spacer" />
          <button type="submit" className="btn btn-primary btn-lg" disabled={!form.canSave} aria-busy={form.pending === "save"}>
            {t(form.missing.length > 0 ? "setupSave" : "setupSaveContinue")}
            {form.pending === "save" ? <Spinner /> : form.missing.length === 0 && <Icon name="arrowRight" />}
          </button>
        </div>
      </form>
    </div>
  );
}

/** Client is one of the two apps to create: what it is for on the left, the
 * steps that create it on the right. */
function Client({ title, what, guide, ready, children }: { title: string; what: string; guide: string; ready: boolean; children: ReactNode }) {
  const { t } = useT();
  return (
    <section className="client" aria-label={title}>
      <div className="client-head">
        <div className="row-wrap">
          <h2>{title}</h2>
          <span className={`badge ${ready ? "badge-ok" : "badge-warn"}`}>
            {ready && <Icon name="check" />}
            {t(ready ? "setupStateSet" : "setupStateMissing")}
          </span>
        </div>
        <p className="small muted">{what}</p>
        <ExternalLink href={guide} className="small">{t("setupGuide")}</ExternalLink>
      </div>
      <ol className="steps-list">{children}</ol>
    </section>
  );
}

/** CredentialField takes one value. A right one gets its check at once; a
 * wrong one is only called out when the user leaves the field. */
function CredentialField({ form, name, help, secret = false }: { form: CredentialsForm; name: CredentialName; help?: string; secret?: boolean }) {
  const { t } = useT();
  const [left, setLeft] = useState(false);
  const [shown, setShown] = useState(false);
  const draft = form.draft(name);
  const right = draft === "set";
  // A value of the .env that is malformed counts until something is typed.
  const wrong = draft === "invalid" ? left : form.typed[name] === "" && form.saved(name) === "invalid";
  const note = wrong ? t(invalidHelp[name]) : help;

  return (
    <div className="field">
      <label htmlFor={name}>{t(labels[name])}</label>
      <div className="field-control">
        <input
          id={name}
          className="input input-code"
          type={secret && !shown ? "password" : "text"}
          value={form.typed[name]}
          placeholder={form.saved(name) === "set" ? t("setupSavedValue") : undefined}
          onChange={(e) => form.type(name, e.target.value)}
          onFocus={() => setLeft(false)}
          onBlur={() => setLeft(true)}
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
          aria-invalid={wrong}
          aria-describedby={note ? `${name}-note` : undefined}
        />
        {right && <span className="field-ok"><Icon name="check" label={t("setupLooksRight")} /></span>}
        {secret && (
          <button type="button" className="btn btn-ghost icon-btn" onClick={() => setShown(!shown)} aria-pressed={shown} aria-label={t("showSecret")} title={t("showSecret")}>
            <Icon name={shown ? "eyeOff" : "eye"} />
          </button>
        )}
      </div>
      {note && <p id={`${name}-note`} className={`small ${wrong ? "field-error" : "muted"}`}>{note}</p>}
    </div>
  );
}
