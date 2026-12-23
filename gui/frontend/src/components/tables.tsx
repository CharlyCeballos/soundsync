import { useState } from "react";
import { useT, type Translate } from "../i18n";
import { ExternalLink, Pager, pageOf } from "./ui";
import { RowStatus, statusKey, whyKey, type Models, type Row } from "../api";

/** videosOf are the rows of a playlist that have a YouTube video. */
export function videosOf({ rows }: Models.PlaylistRun): Row[] {
  return (rows ?? []).filter((r) => r.youtube_video_url);
}

/** VideoTable lists one playlist's YouTube videos: added, kept, removed. */
export function VideoTable({ videos }: { videos: Row[] }) {
  const { t } = useT();
  const [page, setPage] = useState(0);
  if (videos.length === 0) return <p className="panel-row small muted">{t("noVideoRows")}</p>;
  return (
    <>
      <div className="table-wrap">
        <table className="videos">
          <thead>
            <tr><th className="w-pos">{t("colNumber")}</th><th>{t("colVideo")}</th><th className="w-status">{t("colStatus")}</th><th className="w-why">{t("colWhy")}</th><th className="w-link"><span className="visually-hidden">{t("watchOnYouTube")}</span></th></tr>
          </thead>
          <tbody>
            {pageOf(videos, page).map((r, i) => (
              <tr key={`${r.youtube_video_url}-${i}`}>
                <td className="pos num">{r.position ?? "—"}</td>
                <td>
                  <span className="clip" title={r.youtube_title}>{r.youtube_title}</span>
                  <span className="sub">{r.youtube_channel}</span>
                </td>
                <td><StatusBadge status={r.status} /></td>
                <td className="muted">{why(t, r)}</td>
                <td><ExternalLink href={r.youtube_video_url!} className="small">{t("watchOnYouTube")}</ExternalLink></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Pager page={page} total={videos.length} onPage={setPage} />
    </>
  );
}

/** SongTable lists one playlist's Spotify songs, each linked back to Spotify. */
export function SongTable({ playlist }: { playlist: Models.PlaylistRun }) {
  const { t } = useT();
  const [page, setPage] = useState(0);
  const songs = (playlist.rows ?? []).filter((r) => r.position);
  return (
    <>
      <div className="table-wrap">
        <table className="songs">
          <thead>
            <tr><th className="w-pos">{t("colNumber")}</th><th>{t("colSong")}</th><th className="w-status">{t("colStatus")}</th><th className="w-link"><span className="visually-hidden">{t("openSpotify")}</span></th></tr>
          </thead>
          <tbody>
            {pageOf(songs, page).map((r) => (
              <tr key={r.position}>
                <td className="pos num">{r.position}</td>
                <td>
                  {r.spotify_track
                    ? <><span className="clip" title={r.spotify_track}>{r.spotify_track}</span><span className="sub">{r.spotify_artists}</span></>
                    : <span className="muted">—</span>}
                </td>
                <td><StatusBadge status={r.status} /></td>
                <td>{r.spotify_track_url && <ExternalLink href={r.spotify_track_url} className="open-spotify" label={t("openSpotifyAria", { name: r.spotify_track ?? "" })}>{t("openSpotify")}</ExternalLink>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Pager page={page} total={songs.length} onPage={setPage}
        after={<ExternalLink href="https://open.spotify.com/" className="open-spotify">{t("openSpotify")}</ExternalLink>} />
    </>
  );
}

function why(t: Translate, r: Row): string {
  const key = r.why ? whyKey(r.why) : undefined;
  return key ? t(key) : "";
}

const tone: Partial<Record<RowStatus, string>> = {
  [RowStatus.Added]: "badge-ok",
  [RowStatus.ToAdd]: "badge-accent",
  [RowStatus.FailedAdd]: "badge-danger",
  [RowStatus.KeptYours]: "badge-ok",
  [RowStatus.Removed]: "badge-warn",
  [RowStatus.ToRemove]: "badge-warn",
  [RowStatus.DuplicateRemoved]: "badge-warn",
  [RowStatus.DuplicateToRemove]: "badge-warn",
  [RowStatus.NoMatch]: "badge-danger",
  [RowStatus.LeftOut]: "badge-danger",
  [RowStatus.Waiting]: "badge-warn",
  [RowStatus.NotSearchedFailed]: "badge-danger",
};

function StatusBadge({ status }: { status: RowStatus }) {
  const { t } = useT();
  if (status === RowStatus.$zero) return null;
  return <span className={`badge ${tone[status] ?? ""}`}>{t(statusKey[status])}</span>;
}
