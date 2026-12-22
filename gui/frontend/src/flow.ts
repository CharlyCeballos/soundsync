import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { createFlow } from "./flowActions";
import { gateOf } from "./flowState";

/** useFlow is the wizard as the screens see it: what is connected, chosen,
 * planned and written, and the actions that change it. */
export function useFlow() {
  const [{ get, subscribe, actions }] = useState(createFlow);
  const state = useSyncExternalStore(subscribe, get);
  const gate = gateOf(state.status);

  useEffect(() => actions.start(), [actions]);

  // While the user edits .env, check again whenever they come back.
  useEffect(() => {
    if (gate !== "setup") return undefined;
    const onFocus = () => void actions.refreshStatus();
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, [gate, actions]);

  return useMemo(() => ({ ...state, gate, ...actions }), [state, gate, actions]);
}

export type Flow = ReturnType<typeof useFlow>;
