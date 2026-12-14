// WebAuthn ceremonies. The server sends and expects every binary field as
// base64url; the browser API wants ArrayBuffers.

import { api, adoptSession, type SessionState } from "../api/client.ts";
import { t } from "../i18n/index.ts";

export function b64urlToBuffer(s: string): ArrayBuffer {
  const b64 = s.replace(/-/g, "+").replace(/_/g, "/");
  const bin = atob(b64 + "=".repeat((4 - (b64.length % 4)) % 4));
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out.buffer;
}

export function bufferToB64url(buf: ArrayBuffer | null | undefined): string {
  if (!buf) return "";
  let bin = "";
  for (const b of new Uint8Array(buf)) bin += String.fromCharCode(b);
  return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

interface Descriptor {
  type: string;
  id: string;
}

/** What the browser needs to be able to run a ceremony at all. */
export const passkeysSupported = (): boolean =>
  typeof window !== "undefined" &&
  typeof window.PublicKeyCredential !== "undefined" &&
  !!navigator.credentials;

const descriptors = (list: Descriptor[] | undefined) =>
  (list ?? []).map((d) => ({
    type: d.type as PublicKeyCredentialType,
    id: b64urlToBuffer(d.id),
  }));

/** A cancelled prompt is not an error worth showing. */
export function isCancelled(e: unknown): boolean {
  return e instanceof DOMException && e.name === "NotAllowedError";
}

/** Signs in with a passkey: begin, browser prompt, finish. */
export async function passkeyLogin(remember: boolean): Promise<SessionState> {
  const begin = await api<{
    publicKey: {
      challenge: string;
      rpId?: string;
      timeout?: number;
      userVerification?: UserVerificationRequirement;
      allowCredentials?: Descriptor[];
    };
  }>("/api/v1/auth/passkeys/login/begin", { method: "POST", body: {} });
  const pk = begin.publicKey;
  const cred = (await navigator.credentials.get({
    publicKey: {
      challenge: b64urlToBuffer(pk.challenge),
      rpId: pk.rpId,
      timeout: pk.timeout,
      userVerification: pk.userVerification,
      allowCredentials: descriptors(pk.allowCredentials),
    },
  })) as PublicKeyCredential | null;
  if (!cred) throw new Error(t("auth.webauthn.noneChosen"));
  const r = cred.response as AuthenticatorAssertionResponse;
  const s = await api<SessionState>("/api/v1/auth/passkeys/login/finish", {
    method: "POST",
    body: {
      id: cred.id,
      rawId: bufferToB64url(cred.rawId),
      type: cred.type,
      response: {
        clientDataJSON: bufferToB64url(r.clientDataJSON),
        authenticatorData: bufferToB64url(r.authenticatorData),
        signature: bufferToB64url(r.signature),
        userHandle: bufferToB64url(r.userHandle),
      },
      remember,
    },
  });
  return adoptSession(s);
}

export interface PasskeyInfo {
  id: string;
  name: string;
  createdAt: string;
  lastUsedAt: string | null;
}

/** Registers a passkey for the signed-in user. */
export async function passkeyRegister(
  name: string,
  reauth: { password: string; totp?: string },
): Promise<PasskeyInfo> {
  const begin = await api<{
    publicKey: {
      rp: PublicKeyCredentialRpEntity;
      user: { id: string; name: string; displayName: string };
      challenge: string;
      pubKeyCredParams: PublicKeyCredentialParameters[];
      timeout?: number;
      attestation?: AttestationConveyancePreference;
      authenticatorSelection?: AuthenticatorSelectionCriteria;
      excludeCredentials?: Descriptor[];
    };
  }>("/api/v1/auth/passkeys/register/begin", {
    method: "POST",
    body: reauth,
  });
  const pk = begin.publicKey;
  const cred = (await navigator.credentials.create({
    publicKey: {
      rp: pk.rp,
      user: { ...pk.user, id: b64urlToBuffer(pk.user.id) },
      challenge: b64urlToBuffer(pk.challenge),
      pubKeyCredParams: pk.pubKeyCredParams,
      timeout: pk.timeout,
      attestation: pk.attestation,
      authenticatorSelection: pk.authenticatorSelection,
      excludeCredentials: descriptors(pk.excludeCredentials),
    },
  })) as PublicKeyCredential | null;
  if (!cred) throw new Error(t("auth.webauthn.noneCreated"));
  const r = cred.response as AuthenticatorAttestationResponse;
  const done = await api<{ passkey: PasskeyInfo }>(
    "/api/v1/auth/passkeys/register/finish",
    {
      method: "POST",
      body: {
        name: name.trim() || undefined,
        id: cred.id,
        rawId: bufferToB64url(cred.rawId),
        type: cred.type,
        response: {
          clientDataJSON: bufferToB64url(r.clientDataJSON),
          attestationObject: bufferToB64url(r.attestationObject),
        },
      },
    },
  );
  return done.passkey;
}
