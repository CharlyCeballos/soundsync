import assert from "node:assert/strict";
import { test } from "node:test";
import {
  adopted, applyChange, brandOnScreen, gateOf, initialState, livePlan, progressed, spotifyGone, toggled,
  wentBack, youtubeGone, type FlowState,
} from "../src/flowState.ts";

// Only the fields the transitions read; the rest of the models is noise here.
const status = {
  config: { ok: true },
  policyAccepted: true,
  spotify: { id: "me", name: "Charly" },
  youtube: { id: "UC1", title: "Channel" },
} as unknown as NonNullable<FlowState["status"]>;
const plan = { cancelled: false, playlists: [] } as unknown as NonNullable<FlowState["plan"]>;

const state = (patch: Partial<FlowState>): FlowState => ({ ...initialState("en"), status, ...patch });

test("the gates open in order: settings, consent, wizard", () => {
  assert.equal(gateOf(null), "loading");
  assert.equal(gateOf({ ...status, config: { ...status.config, ok: false }, policyAccepted: false }), "setup");
  assert.equal(gateOf({ ...status, policyAccepted: false }), "privacy");
  assert.equal(gateOf(status), "flow");
});

test("no view names a brand while the other one's mark is on screen", () => {
  const cases: [string, Partial<FlowState>, ReturnType<typeof brandOnScreen>][] = [
    ["before the wizard", { status: { ...status, policyAccepted: false } }, null],
    ["step 1 is Spotify's, even with YouTube connected", { step: 1 }, "spotify"],
    ["step 2 without a channel asks for it, with no mark", { step: 2, status: { ...status, youtube: null } }, null],
    ["step 2 is YouTube's", { step: 2, planView: "spotify" }, "youtube"],
    ["step 2 with a plan follows the view chosen", { step: 2, plan, planView: "spotify" }, "spotify"],
    ["a stopped search has no Spotify view", { step: 2, plan: { ...plan, cancelled: true }, planView: "spotify" }, "youtube"],
    ["step 3 is YouTube's", { step: 3, plan, planView: "spotify" }, "youtube"],
  ];
  for (const [name, patch, want] of cases) assert.equal(brandOnScreen(state(patch)), want, name);
});

test("a stopped search leaves no plan to write", () => {
  assert.equal(livePlan({ plan }), plan);
  assert.equal(livePlan({ plan: { ...plan, cancelled: true } }), null);
  assert.equal(livePlan({ plan: null }), null);
});

test("disconnecting YouTube on Done goes back to step 2 and keeps the choice", () => {
  const after = applyChange(state({ step: 3, selected: ["a"], plan, result: plan }), youtubeGone);
  assert.equal(after.step, 2);
  assert.equal(after.status?.youtube, null);
  assert.deepEqual([after.plan, after.result, after.selected], [null, null, ["a"]]);
  assert.equal(applyChange(state({ step: 1 }), youtubeGone).step, 1);
});

test("disconnecting Spotify forgets the library, the choice and the copy", () => {
  const after = applyChange(state({ step: 2, playlists: [], selected: ["a"], plan, privacy: "public" }), spotifyGone);
  assert.deepEqual([after.step, after.playlists, after.selected, after.plan], [1, null, [], null]);
  assert.equal(after.status?.spotify, null);
  assert.equal(after.status?.youtube, status.youtube);
  assert.equal(after.privacy, "public");
});

test("going back drops the copy only on step 1, and never under a running step", () => {
  const onPlan = state({ step: 2, plan });
  assert.deepEqual([applyChange(onPlan, wentBack(1)).step, applyChange(onPlan, wentBack(1)).plan], [1, null]);
  assert.equal(applyChange(state({ step: 3, plan }), wentBack(2)).plan, plan);
  assert.equal(applyChange(onPlan, wentBack(3)).step, 2);
  assert.equal(applyChange(state({ step: 2, busy: "plan" }), wentBack(1)).step, 2);
});

test("choices and progress build up without touching the others", () => {
  let s = applyChange(state({}), toggled("a"));
  s = applyChange(s, toggled("b"));
  s = applyChange(s, toggled("a"));
  assert.deepEqual(s.selected, ["b"]);

  s = applyChange(applyChange(s, adopted("b", "PL1")), adopted("c", ""));
  assert.deepEqual(s.adopt, { b: "PL1", c: "" });

  const event = { sourceId: "b", step: "search", done: 1, total: 2 };
  s = applyChange(applyChange(s, progressed(event)), progressed({ ...event, done: 2 }));
  assert.deepEqual(s.progress, { b: { ...event, done: 2 } });
});
