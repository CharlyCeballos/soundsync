import { useEffect, useMemo, useState } from "react";
import type { Flow } from "../flow";
import { useT } from "../i18n";
import { Icon } from "../components/Icon";
import { ActionBar, Banner, ExternalLink, Pager, SkeletonRows, SpotifyAttribution, pageOf } from "../components/ui";
import type { Models } from "../api";
import { Connect } from "./Connect";

const SPOTIFY_HOME = "https://open.spotify.com/";

/** Choose is step 1, the Spotify view: the user's library, to pick from. */
export function Choose({ flow }: { flow: Flow }) {
  const { t } = useT();
  const account = flow.status?.spotify;
  const { playlists, busy, error, loadPlaylists } = flow;
  useEffect(() => {
    if (account && playlists === null && busy === null && !error) void loadPlaylists(false);
  }, [account, playlists, busy, error, loadPlaylists]);

  if (!account) return <div key="connect" className="page"><Connect flow={flow} provider="spotify" /></div>;
  return (
    <div key="library" className="page">
      <div className="attribution">
        <SpotifyAttribution />
        <div className="row small">
          <span className="muted">{t("connectedAs", { name: account.name })}</span>
          <button type="button" className="btn btn-ghost" onClick={() => void flow.disconnectSpotify()} disabled={busy !== null}>
            {t("disconnect")}
          </button>
        </div>
      </div>
      <div className="page-head">
        <h1>{t("chooseTitle")}</h1>
      </div>
      <Library flow={flow} />
    </div>
  );
}

function Library({ flow }: { flow: Flow }) {
  const { t } = useT();
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const { playlists, selected, busy, error } = flow;

  const filterBy = (text: string) => {
    setQuery(text);
    setPage(0);
  };

  const visible = useMemo(() => {
    const q = query.trim().toLocaleLowerCase();
    const all = playlists ?? [];
    return q ? all.filter((p) => p.name.toLocaleLowerCase().includes(q)) : all;
  }, [playlists, query]);

  return (
    <>
      <div className="row">
        <div className="search">
          <Icon name="search" />
          <label className="visually-hidden" htmlFor="filter">{t("filterLabel")}</label>
          <input id="filter" className="input input-search" type="search" placeholder={t("filterPlaceholder")} value={query} onChange={(e) => filterBy(e.target.value)} />
        </div>
        <span className="spacer" />
        <button type="button" className="btn btn-secondary" onClick={() => void flow.loadPlaylists(true)} disabled={busy !== null}>
          <Icon name="refresh" />
          {t("refreshList")}
        </button>
      </div>

      {error && <Banner tone="error">{error}</Banner>}

      {playlists === null ? (
        !error && <div className="panel" aria-busy><SkeletonRows count={6} label={t("loadingPlaylists")} /></div>
      ) : (
        <>
          <div className="panel" aria-busy={busy === "playlists"}>
            {playlists.length === 0 ? (
              <p className="panel-pad muted">{t("emptyLibrary")}</p>
            ) : visible.length === 0 ? (
              <div className="panel-pad row-wrap">
                <p className="muted">{t("noFilterMatch", { query })}</p>
                <button type="button" className="btn btn-ghost" onClick={() => filterBy("")}>{t("clearFilter")}</button>
              </div>
            ) : (
              <>
                <ul className="list enter">
                  {pageOf(visible, page).map((p) => <PlaylistRow key={p.id} playlist={p} chosen={selected.includes(p.id)} onToggle={() => flow.toggle(p.id)} />)}
                </ul>
                <Pager page={page} total={visible.length} onPage={setPage}
                  after={<ExternalLink href={SPOTIFY_HOME} className="open-spotify">{t("openSpotify")}</ExternalLink>} />
              </>
            )}
          </div>

          <ActionBar note={<span className="num" aria-live="polite">{selected.length > 0 ? <strong>{t("selectedCount", { count: selected.length })}</strong> : t("chooseHint")}</span>}>
            <button type="button" className="btn btn-primary btn-lg" disabled={selected.length === 0 || busy !== null} onClick={() => void flow.review()}>
              {t("continue")}
              <Icon name="arrowRight" />
            </button>
          </ActionBar>
        </>
      )}
    </>
  );
}

function PlaylistRow({ playlist: p, chosen, onToggle }: { playlist: Models.SourcePlaylist; chosen: boolean; onToggle: () => void }) {
  const { t } = useT();
  const followed = p.access === "followed";
  return (
    <li className={followed ? "disabled" : chosen ? "selected" : undefined}>
      <label className="pick">
        <input type="checkbox" checked={chosen} disabled={followed} onChange={onToggle} />
        <span className="item-main">
          <span className="item-title" title={p.name}>{p.name}</span>
          <span className="item-sub">
            {followed
              ? t("followedNote", { owner: p.owner })
              : <>
                  {p.tracks >= 0 && <span className="num">{t("songs", { count: p.tracks })}</span>}
                  {p.access === "collaborative" && <> · {t("collaborative")}</>}
                </>}
          </span>
        </span>
      </label>
      <ExternalLink href={p.url} className="open-spotify" label={t("openSpotifyAria", { name: p.name })}>
        {t("openSpotify")}
      </ExternalLink>
    </li>
  );
}
