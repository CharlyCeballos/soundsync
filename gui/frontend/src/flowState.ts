// The wizard's state and its transitions, as plain data: no React, no
// backend, so node --test checks them directly (test/flowState.test.ts).
import type { LoginURL, Models, Privacy, Progress } from "./api";
import type { Lang } from "./i18n/translator";

export type Gate = "loading" | "setup" | "privacy" | "flow";
export type Step = 1 | 2 | 3;
export type Busy = null | "spotify" | "youtube" | "playlists" | "resolve" | "plan" | "write" | "report";
export type Brand = "spotify" | "youtube";

/** CopyState is what one copy builds up; going back to step 1 drops it. */
type CopyState = {
  dests: Models.DestinationView[] | null;
  /** Spotify playlist ID to the YouTube playlist to use; "" creates one. */
  adopt: Record<string, string>;
  plan: Models.RunView | null;
  planView: Brand;
  result: Models.RunView | null;
  progress: Record<string, Progress>;
  stoppedNote: boolean;
  savedPath: string | null;
};

export type FlowState = CopyState & {
  status: Models.Status | null;
  quota: Models.QuotaView | null;
  lang: Lang;
  update: Models.Release | null;
  step: Step;
  playlists: Models.SourcePlaylist[] | null;
  selected: string[];
  privacy: Privacy;
  busy: Busy;
  login: LoginURL | null;
  error: string | null;
};

/** A Change is a patch, or a transition that computes one from the state. */
export type Change = Partial<FlowState> | ((state: FlowState) => Partial<FlowState>);

export function applyChange(state: FlowState, change: Change): FlowState {
  return { ...state, ...(typeof change === "function" ? change(state) : change) };
}

export const noCopy: CopyState = {
  dests: null,
  adopt: {},
  plan: null,
  planView: "youtube",
  result: null,
  progress: {},
  stoppedNote: false,
  savedPath: null,
};

export function initialState(lang: Lang): FlowState {
  return {
    ...noCopy,
    status: null,
    quota: null,
    lang,
    update: null,
    step: 1,
    playlists: null,
    selected: [],
    privacy: "private",
    busy: null,
    login: null,
    error: null,
  };
}

export function toggled(id: string) {
  return ({ selected }: FlowState): Partial<FlowState> => ({
    selected: selected.includes(id) ? selected.filter((other) => other !== id) : [...selected, id],
  });
}

export function progressed(event: Progress) {
  return ({ progress }: FlowState): Partial<FlowState> => ({ progress: { ...progress, [event.sourceId]: event } });
}

export function adopted(sourceId: string, playlistId: string) {
  return ({ adopt }: FlowState): Partial<FlowState> => ({ adopt: { ...adopt, [sourceId]: playlistId } });
}

export function spotifyConnected(account: Models.Account) {
  return ({ status }: FlowState): Partial<FlowState> => ({ status: status && { ...status, spotify: account } });
}

export function youtubeConnected(channel: Models.Channel) {
  return ({ status }: FlowState): Partial<FlowState> => ({ status: status && { ...status, youtube: channel } });
}

/** Without Spotify there is no library to choose from, nor a copy of it. */
export function spotifyGone({ status }: FlowState): Partial<FlowState> {
  return { ...noCopy, status: status && { ...status, spotify: null }, playlists: null, selected: [], step: 1 };
}

/** Without YouTube the copy is gone, but not the choice: step 2 asks for
 * the channel again (todo R.1). */
export function youtubeGone({ status, step }: FlowState): Partial<FlowState> {
  return { ...noCopy, status: status && { ...status, youtube: null }, step: step === 3 ? 2 : step };
}

/** wentBack only moves to an earlier step, and never under a running one. */
export function wentBack(target: Step) {
  return ({ step, busy }: FlowState): Partial<FlowState> => {
    if (target >= step || busy) return {};
    return target === 1 ? { ...noCopy, step: target } : { step: target };
  };
}

export function gateOf(status: Models.Status | null): Gate {
  if (!status) return "loading";
  if (!status.config.ok) return "setup";
  if (!status.policyAccepted) return "privacy";
  return "flow";
}

/** livePlan is the plan step 2 shows: a stopped search has none. */
export function livePlan({ plan }: Pick<FlowState, "plan">): Models.RunView | null {
  return plan && !plan.cancelled ? plan : null;
}

/** brandOnScreen names the platform whose mark the current view shows;
 * nothing else on screen may show the other one (docs/compliance.md). */
export function brandOnScreen(state: FlowState): Brand | null {
  if (gateOf(state.status) !== "flow") return null;
  if (state.step === 1) return "spotify";
  if (!state.status?.youtube) return null;
  return state.step === 2 && livePlan(state) && state.planView === "spotify" ? "spotify" : "youtube";
}
