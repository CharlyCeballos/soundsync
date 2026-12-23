import type { Models } from "../api";
import { locales, useT } from "../i18n";
import { Icon } from "./Icon";

const LOW_FROM = 0.8; // of the day's allowance: from here on the bar warns

/** QuotaStrip is today's use of the YouTube quota, in view on every screen.
 * It is plain text, without a mark: the Spotify views have it too. */
export function QuotaStrip({ quota }: { quota: Models.QuotaView | null }) {
  const { t, lang } = useT();
  return (
    <section className="quota" aria-labelledby="quota-title">
      <span id="quota-title">{t("quotaTitle")}</span>
      {quota && (
        <>
          <Meter label={t("quotaSearches")} hint={t("quotaSearchesHint")} used={quota.searches} perDay={quota.searchesPerDay} />
          <Meter label={t("quotaUnits")} hint={t("quotaUnitsHint")} used={quota.units} perDay={quota.unitsPerDay} />
          <span>{t("quotaResets", { time: new Date(quota.resetsAt).toLocaleTimeString(locales[lang], { timeStyle: "short" }) })}</span>
        </>
      )}
    </section>
  );
}

function Meter({ label, hint, used, perDay }: { label: string; hint: string; used: number; perDay: number }) {
  const { t } = useT();
  const level = used >= perDay ? "spent" : used >= perDay * LOW_FROM ? "low" : "";
  return (
    <label className={`quota-item ${level}`} title={hint}>
      {level && <Icon name={level === "spent" ? "alert" : "warning"} />}
      {label}
      <meter value={used} max={perDay} />
      <span className="num">{t("quotaOf", { used, perDay })}</span>
    </label>
  );
}
