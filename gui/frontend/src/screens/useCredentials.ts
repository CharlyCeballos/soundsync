import { useEffect, useState } from "react";
import { Settings, type Models } from "../api";
import type { Flow } from "../flow";

export type Credentials = Models.Credentials;
export type CredentialName = keyof Credentials;
export type CredentialState = "set" | "missing" | "invalid";

/** The setting of the .env behind each value of the form. */
const settingOf: Record<CredentialName, string> = {
  spotifyClientId: "SPOTIFY_CLIENT_ID",
  googleClientId: "GOOGLE_CLIENT_ID",
  googleClientSecret: "GOOGLE_CLIENT_SECRET",
};
export const credentialNames = Object.keys(settingOf) as CredentialName[];

const nothingTyped: Credentials = { spotifyClientId: "", googleClientId: "", googleClientSecret: "" };

const stateIn = (fields: Models.ConfigField[] | null | undefined, name: CredentialName) =>
  (fields?.find((f) => f.name === settingOf[name])?.state ?? "missing") as CredentialState;

/** useCredentials holds what is typed until it is saved. It never leaves
 * this screen for the wizard's state: one value is a secret. */
export function useCredentials(flow: Flow) {
  const [typed, setTyped] = useState(nothingTyped);
  const [checked, setChecked] = useState<{ typed: Credentials; fields: Models.ConfigField[] | null } | null>(null);
  const [pending, setPending] = useState<"save" | "import" | null>(null);

  useEffect(() => {
    let stale = false;
    void Settings.CheckCredentials(typed).then((fields) => {
      if (!stale) setChecked({ typed, fields });
    });
    return () => { stale = true; };
  }, [typed]);

  const saved = (name: CredentialName) => stateIn(flow.status?.config.fields, name);
  /** The state of what is typed, or null while there is nothing to judge. */
  const draft = (name: CredentialName): CredentialState | null =>
    typed[name].trim() === "" || checked?.typed[name] !== typed[name] ? null : stateIn(checked.fields, name);

  const anyTyped = credentialNames.some((name) => typed[name].trim() !== "");
  const allRight = credentialNames.every((name) => typed[name].trim() === "" || draft(name) === "set");

  const wait = async (kind: "save" | "import", call: () => Promise<boolean>) => {
    setPending(kind);
    const ok = await call();
    setPending(null);
    return ok;
  };

  return {
    typed,
    type: (name: CredentialName, value: string) => setTyped((cur) => ({ ...cur, [name]: value })),
    saved,
    draft,
    pending,
    canSave: anyTyped && allRight && pending === null,
    missing: credentialNames.filter((name) => saved(name) !== "set" && draft(name) !== "set"),
    async save() {
      if (await wait("save", () => flow.saveCredentials(typed))) setTyped(nothingTyped);
    },
    async importGoogle() {
      if (await wait("import", flow.importGoogleClient)) setTyped((cur) => ({ ...nothingTyped, spotifyClientId: cur.spotifyClientId }));
    },
  };
}

export type CredentialsForm = ReturnType<typeof useCredentials>;
