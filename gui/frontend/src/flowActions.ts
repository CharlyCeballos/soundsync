import type { CancellablePromise } from "@wailsio/runtime";
import { Accounts, Copy, Settings, isCancel, messageOf, onLoginURL, onProgress, type Models } from "./api";
import {
  adopted, applyChange, initialState, noCopy, progressed, spotifyConnected, spotifyGone, toggled, wentBack, youtubeConnected,
  youtubeGone, type Busy, type Change, type FlowState, type Step,
} from "./flowState";
import { asLang, type Lang } from "./i18n/translator";

const LANG_KEY = "soundsync.lang";

function storedLang(): Lang | null {
  try {
    const v = localStorage.getItem(LANG_KEY);
    return v === "es" || v === "en" ? v : null;
  } catch {
    return null; // storage may be unavailable; the system language is used
  }
}

function rememberLang(lang: Lang) {
  try {
    localStorage.setItem(LANG_KEY, lang);
  } catch {
    // not remembered: fine, the system language applies next time
  }
}

/** createFlow holds the wizard outside React: the state, always current for
 * an action that waited on the backend, and actions that never change. */
export function createFlow() {
  let state = initialState(storedLang() ?? "es");
  const listeners = new Set<() => void>();
  let pending: CancellablePromise<unknown> | null = null;

  const get = () => state;
  const subscribe = (listener: () => void) => {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  };
  const set = (change: Change) => {
    state = applyChange(state, change);
    for (const listener of listeners) listener();
  };
  const fail = (err: unknown) => set({ error: messageOf(err) });

  /** run tracks one backend call: busy state, cancel handle, errors. The
   * outcome and the end of the wait reach the screen together. */
  async function run<T>(kind: Exclude<Busy, null>, call: () => CancellablePromise<T>, done: (value: T) => Change, failed: Partial<FlowState> = {}): Promise<boolean> {
    const idle = { busy: null, login: null };
    set({ busy: kind, error: null });
    const promise = call();
    pending = promise as CancellablePromise<unknown>;
    try {
      const value = await promise;
      set((s) => ({ ...applyChange(s, done(value)), ...idle }));
      return true;
    } catch (err) {
      set({ ...failed, ...idle, ...(isCancel(err) ? {} : { error: messageOf(err) }) });
      return false;
    } finally {
      pending = null;
    }
  }

  /** attempt is for the calls that only change the settings: any failure is
   * shown, and the status is read again either way. */
  const attempt = async (call: () => Promise<unknown>): Promise<boolean> => {
    set({ error: null });
    let ok = true;
    try {
      ok = (await call()) !== false;
    } catch (err) {
      fail(err);
      ok = false;
    }
    await refreshStatus();
    return ok;
  };

  const refreshStatus = async () => {
    try {
      set({ status: await Settings.Status() });
    } catch (err) {
      fail(err);
    }
  };

  const loadPlaylists = (refresh: boolean) => run("playlists", () => Accounts.Playlists(refresh), (playlists) => ({ playlists }));

  const resolve = () => {
    set(noCopy);
    return run("resolve", () => Copy.Resolve(state.selected), (dests) => ({ dests }));
  };

  const actions = {
    /** start loads the first screen and listens to the backend; it returns
     * how to stop listening. */
    start() {
      void (async () => {
        // The backend words the status: tell it the language first.
        const chosen = storedLang();
        if (chosen) await Settings.SetLanguage(chosen).catch(() => undefined);
        await refreshStatus();
        if (!chosen) set((s) => ({ lang: asLang(s.status?.language) }));
        set({ update: await Settings.CheckUpdate().catch(() => null) });
      })();
      const offLogin = onLoginURL((login) => set({ login }));
      const offProgress = onProgress((event) => set(progressed(event)));
      return () => {
        offLogin();
        offProgress();
      };
    },

    refreshStatus,
    /** refreshQuota keeps the last figures if it fails: the next try is
     * seconds away. */
    refreshQuota: () => Copy.Quota().then((quota) => set({ quota }), () => undefined),
    async setLang(lang: Lang) {
      set({ lang });
      rememberLang(lang);
      await Settings.SetLanguage(lang).catch(fail);
      await refreshStatus(); // what is wrong with the settings, in the new language
    },
    dismissUpdate: () => set({ update: null }),

    acceptPolicy: () => attempt(() => Settings.AcceptPolicy()),
    createConfig: () => attempt(() => Settings.CreateConfigFile()),
    saveCredentials: (credentials: Models.Credentials) => attempt(() => Settings.SaveCredentials(credentials)),
    /** false also when the user closes the dialog without a file. */
    importGoogleClient: () => attempt(() => Settings.ImportGoogleClient()),
    openConfigFile: () => Settings.OpenConfigFile().catch(fail),

    /** cancel abandons a login the user will not finish in the browser. */
    cancel() {
      void pending?.cancel();
    },
    /** stop ends a search or a write early; it still returns what it did. */
    stop() {
      void Copy.Stop();
    },

    /** The choose screen asks for the playlists once there is an account. */
    connectSpotify: () => run("spotify", () => Accounts.ConnectSpotify(), (account) => (account ? spotifyConnected(account) : {})),
    async disconnectSpotify() {
      await Accounts.DisconnectSpotify().catch(fail);
      set(spotifyGone);
      await refreshStatus();
    },
    loadPlaylists,
    toggle: (id: string) => set(toggled(id)),

    async review() {
      set({ step: 2 });
      if (state.status?.youtube) await resolve();
    },
    async connectYouTube() {
      const connected = await run("youtube", () => Accounts.ConnectYouTube(), (channel) => (channel ? youtubeConnected(channel) : {}));
      if (connected) await resolve();
    },
    async disconnectYouTube() {
      await Accounts.DisconnectYouTube().catch(fail);
      set(youtubeGone);
      await refreshStatus();
    },
    setAdopt: (sourceId: string, playlistId: string) => set(adopted(sourceId, playlistId)),
    setPrivacy: (privacy: FlowState["privacy"]) => set({ privacy }),
    setPlanView: (planView: FlowState["planView"]) => set({ planView }),

    findSongs() {
      set({ progress: {}, stoppedNote: false });
      const { adopt, privacy } = state;
      return run("plan", () => Copy.Plan({ adopt, privacy }), (plan) => (plan ? { plan, stoppedNote: plan.cancelled } : {}));
    },
    write() {
      set({ step: 3, progress: {} });
      return run("write", () => Copy.Write(), (result) => (result ? { result } : { step: 2 }), { step: 2 });
    },
    saveReport(format: "csv" | "json") {
      set({ savedPath: null });
      return run("report", () => Copy.SaveReport(format), (path) => ({ savedPath: path || null }));
    },

    goTo: (target: Step) => set(wentBack(target)),
    startOver: () => set({ ...noCopy, selected: [], step: 1 }),
  };

  return { get, subscribe, actions };
}
