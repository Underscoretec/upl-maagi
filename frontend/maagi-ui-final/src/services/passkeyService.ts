/**
 * Passkey/WebAuthn service – aligned with maagi-ui implementation.
 * Uses native WebAuthn API with server-option transformation and credential
 * serialization so the backend receives the expected format.
 */

import { authApi } from './authApi'

// --- Helpers (same as maagi-ui) ---

function base64UrlToUint8Array(base64Url: string): Uint8Array {
  let base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/')
  const padding = '='.repeat((4 - (base64.length % 4)) % 4)
  base64 = base64 + padding
  const rawData = atob(base64)
  const outputArray = new Uint8Array(rawData.length)
  for (let i = 0; i < rawData.length; i++) {
    outputArray[i] = rawData.charCodeAt(i)
  }
  return outputArray
}

function arrayBufferToBase64Url(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i] ?? 0)
  }
  const base64 = btoa(binary)
  return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

function transformCreationOptions(
  serverOptions: Record<string, unknown> & { challenge: string; user: { id: string; [k: string]: unknown } },
): PublicKeyCredentialCreationOptions {
  const challengeStr = typeof serverOptions.challenge === 'string' ? serverOptions.challenge : ''
  const user = serverOptions.user as { id: string; name?: string; displayName?: string }
  const options = {
    ...serverOptions,
    challenge: base64UrlToUint8Array(challengeStr) as unknown as BufferSource,
    user: {
      id: base64UrlToUint8Array(user.id) as unknown as BufferSource,
      name: user.name ?? '',
      displayName: user.displayName ?? user.name ?? '',
    },
  } as PublicKeyCredentialCreationOptions
  if (serverOptions.excludeCredentials && Array.isArray(serverOptions.excludeCredentials)) {
    options.excludeCredentials = serverOptions.excludeCredentials.map((cred: { id: string; [k: string]: unknown }) => ({
      type: 'public-key' as const,
      id: base64UrlToUint8Array(cred.id) as unknown as BufferSource,
    }))
  }
  return options
}

function serializeCreationCredential(credential: PublicKeyCredential): string {
  const attestationResponse = credential.response as AuthenticatorAttestationResponse
  const rawIdAb = credential.rawId instanceof ArrayBuffer
    ? credential.rawId
    : (credential.rawId as ArrayBufferView).buffer as ArrayBuffer
  const serialized: Record<string, unknown> = {
    id: credential.id,
    rawId: arrayBufferToBase64Url(rawIdAb),
    type: credential.type,
    response: {
      attestationObject: arrayBufferToBase64Url(attestationResponse.attestationObject),
      clientDataJSON: arrayBufferToBase64Url(attestationResponse.clientDataJSON),
    },
  }
  if (typeof credential.getClientExtensionResults === 'function') {
    serialized.clientExtensionResults = credential.getClientExtensionResults()
  }
  return JSON.stringify(serialized)
}

function transformRequestOptions(
  serverOptions: Record<string, unknown> & { challenge: string },
): PublicKeyCredentialRequestOptions {
  const challengeStr = typeof serverOptions.challenge === 'string' ? serverOptions.challenge : ''
  const options: PublicKeyCredentialRequestOptions = {
    ...serverOptions,
    challenge: base64UrlToUint8Array(challengeStr) as unknown as BufferSource,
  }
  if (serverOptions.allowCredentials && Array.isArray(serverOptions.allowCredentials)) {
    options.allowCredentials = serverOptions.allowCredentials.map(
      (cred: { id: string; [k: string]: unknown }) => ({
        type: 'public-key' as const,
        id: base64UrlToUint8Array(cred.id) as unknown as BufferSource,
      }),
    )
  }
  return options
}

export class PasskeyService {
  isSupported(): boolean {
    return (
      typeof window !== 'undefined' &&
      typeof navigator !== 'undefined' &&
      'credentials' in navigator &&
      navigator.credentials !== null &&
      typeof navigator.credentials.create === 'function' &&
      typeof navigator.credentials.get === 'function'
    )
  }

  async isPlatformAuthenticatorAvailable(): Promise<boolean> {
    if (!this.isSupported()) return false
    try {
      return await PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()
    } catch {
      return false
    }
  }

  /**
   * Passkey login – get options, get assertion, finish with backend.
   */
  async login(email?: string): Promise<void> {
    if (!this.isSupported()) {
      throw new Error('Passkeys are not supported in this browser')
    }
    const { options: rawOptions, session_id } = await authApi.beginPasskeyLogin(email)
    const serverOptions = (rawOptions as { publicKey?: PublicKeyCredentialRequestOptions })?.publicKey ?? rawOptions
    const options = transformRequestOptions(serverOptions as Record<string, unknown> & { challenge: string })
    const credential = await this.getAssertion(options)
    const credentialResponse = this.serializeAssertionCredential(credential)
    await authApi.finishPasskeyLogin(session_id, credentialResponse)
  }

  private serializeAssertionCredential(credential: PublicKeyCredential): string {
    const assertionResponse = credential.response as AuthenticatorAssertionResponse
    const serialized: Record<string, unknown> = {
      id: credential.id,
      rawId: arrayBufferToBase64Url(credential.rawId),
      type: credential.type,
      response: {
        authenticatorData: arrayBufferToBase64Url(assertionResponse.authenticatorData),
        clientDataJSON: arrayBufferToBase64Url(assertionResponse.clientDataJSON),
        signature: arrayBufferToBase64Url(assertionResponse.signature),
        userHandle: assertionResponse.userHandle
          ? arrayBufferToBase64Url(assertionResponse.userHandle)
          : null,
      },
    }
    if (typeof credential.getClientExtensionResults === 'function') {
      serialized.clientExtensionResults = credential.getClientExtensionResults()
    }
    return JSON.stringify(serialized)
  }

  private async getAssertion(
    options: PublicKeyCredentialRequestOptions,
  ): Promise<PublicKeyCredential> {
    const credential = (await navigator.credentials.get({
      publicKey: options,
    })) as PublicKeyCredential | null
    if (!credential) {
      throw new Error('Passkey login was cancelled')
    }
    return credential
  }

  /**
   * Register a new passkey for the authenticated user.
   * Mirrors maagi-ui: begin (get options), transform options, native create, serialize, finish.
   */
  async registerPasskey(credentialName?: string): Promise<void> {
    if (!this.isSupported()) {
      throw new Error('Passkeys are not supported in this browser')
    }
    if (!authApi.isAuthenticated()) {
      throw new Error('You must be logged in to register a passkey')
    }

    const data = await authApi.beginAuthenticatedPasskeyRegistration()
    const rawOptions = data.options as { publicKey?: Record<string, unknown> & { challenge: string; user: { id: string } } } | undefined
    const serverOptions = rawOptions?.publicKey ?? data.options
    if (!serverOptions || typeof serverOptions !== 'object' || !('challenge' in serverOptions)) {
      throw new Error('Invalid registration options from server')
    }
    const creationOptions = transformCreationOptions(
      serverOptions as Record<string, unknown> & { challenge: string; user: { id: string; [k: string]: unknown } },
    )

    const credential = (await navigator.credentials.create({
      publicKey: creationOptions,
    })) as PublicKeyCredential | null

    if (!credential) {
      throw new Error('Credential creation was cancelled')
    }

    const credentialResponse = serializeCreationCredential(credential)
    await authApi.finishAuthenticatedPasskeyRegistration(
      data.session_id,
      credentialResponse,
      credentialName,
    )
  }
}

export const passkeyService = new PasskeyService()
