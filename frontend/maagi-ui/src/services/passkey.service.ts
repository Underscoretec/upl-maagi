/**
 * Passkey/WebAuthn Authentication Service
 * Handles passwordless authentication via WebAuthn/FIDO2 passkeys
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { LoginResponse } from '@/types/auth'

// WebAuthn types
export interface PasskeyRegistrationOptions {
  options: PublicKeyCredentialCreationOptions
  sessionId: string
}

export interface PasskeyLoginOptions {
  options: PublicKeyCredentialRequestOptions
  sessionId: string
}

export interface PasskeyCredential {
  id: string
  name: string
  createdAt: string
  lastUsedAt?: string
  isActive: boolean
}

export interface BeginRegistrationRequest {
  email: string
  invitationToken: string
  firstName?: string
  lastName?: string
}

export interface FinishRegistrationRequest {
  sessionId: string
  credentialResponse: string
  credentialName?: string
  userId: string
  tenantId: string
}

export interface BeginLoginRequest {
  email?: string
  tenantId?: string
}

export interface FinishLoginRequest {
  sessionId: string
  credentialResponse: string
}

export interface PasskeyAuthResponse extends LoginResponse {
  // Extends standard LoginResponse
}

// Helper functions for WebAuthn credential encoding/decoding
function base64UrlToUint8Array(base64Url: string): Uint8Array {
  // Replace URL-safe characters and add padding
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

function uint8ArrayToBase64Url(array: Uint8Array): string {
  let binary = ''
  for (let i = 0; i < array.length; i++) {
    binary += String.fromCharCode(array[i])
  }
  const base64 = btoa(binary)
  return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

function arrayBufferToBase64Url(buffer: ArrayBuffer): string {
  return uint8ArrayToBase64Url(new Uint8Array(buffer))
}

// Transform server options to WebAuthn API format
function transformCreationOptions(
  serverOptions: any
): PublicKeyCredentialCreationOptions {
  const options: PublicKeyCredentialCreationOptions = {
    ...serverOptions,
    challenge: base64UrlToUint8Array(serverOptions.challenge),
    user: {
      ...serverOptions.user,
      id: base64UrlToUint8Array(serverOptions.user.id)
    }
  }

  if (serverOptions.excludeCredentials) {
    options.excludeCredentials = serverOptions.excludeCredentials.map(
      (cred: any) => ({
        ...cred,
        id: base64UrlToUint8Array(cred.id)
      })
    )
  }

  return options
}

function transformRequestOptions(
  serverOptions: any
): PublicKeyCredentialRequestOptions {
  const options: PublicKeyCredentialRequestOptions = {
    ...serverOptions,
    challenge: base64UrlToUint8Array(serverOptions.challenge)
  }

  if (serverOptions.allowCredentials) {
    options.allowCredentials = serverOptions.allowCredentials.map(
      (cred: any) => ({
        ...cred,
        id: base64UrlToUint8Array(cred.id)
      })
    )
  }

  return options
}

// Serialize credential for sending to server
function serializeCreationCredential(credential: PublicKeyCredential): string {
  const attestationResponse =
    credential.response as AuthenticatorAttestationResponse

  const serialized = {
    id: credential.id,
    rawId: arrayBufferToBase64Url(credential.rawId),
    type: credential.type,
    response: {
      attestationObject: arrayBufferToBase64Url(
        attestationResponse.attestationObject
      ),
      clientDataJSON: arrayBufferToBase64Url(
        attestationResponse.clientDataJSON
      )
    }
  }

  // Add extensions if available
  if (credential.getClientExtensionResults) {
    ;(serialized as any).clientExtensionResults =
      credential.getClientExtensionResults()
  }

  return JSON.stringify(serialized)
}

function serializeAssertionCredential(credential: PublicKeyCredential): string {
  const assertionResponse =
    credential.response as AuthenticatorAssertionResponse

  const serialized = {
    id: credential.id,
    rawId: arrayBufferToBase64Url(credential.rawId),
    type: credential.type,
    response: {
      authenticatorData: arrayBufferToBase64Url(
        assertionResponse.authenticatorData
      ),
      clientDataJSON: arrayBufferToBase64Url(assertionResponse.clientDataJSON),
      signature: arrayBufferToBase64Url(assertionResponse.signature),
      userHandle: assertionResponse.userHandle
        ? arrayBufferToBase64Url(assertionResponse.userHandle)
        : null
    }
  }

  // Add extensions if available
  if (credential.getClientExtensionResults) {
    ;(serialized as any).clientExtensionResults =
      credential.getClientExtensionResults()
  }

  return JSON.stringify(serialized)
}

class PasskeyService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 30000 // Longer timeout for WebAuthn operations
    })
  }

  /**
   * Check if WebAuthn is supported by the browser
   */
  isSupported(): boolean {
    return (
      typeof window !== 'undefined' &&
      window.PublicKeyCredential !== undefined &&
      typeof window.PublicKeyCredential === 'function'
    )
  }

  /**
   * Check if platform authenticator (Touch ID, Face ID, Windows Hello) is available
   */
  async isPlatformAuthenticatorAvailable(): Promise<boolean> {
    if (!this.isSupported()) return false

    try {
      return await PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()
    } catch {
      return false
    }
  }

  /**
   * Begin passkey registration for invitation acceptance
   */
  async beginRegistration(
    request: BeginRegistrationRequest
  ): Promise<PasskeyRegistrationOptions> {
    try {
      const payload = {
        email: request.email,
        invitation_token: request.invitationToken,
        first_name: request.firstName,
        last_name: request.lastName
      }

      const response = await this.client.post<
        ApiResponse<{ options: any; session_id: string }>
      >('/auth/passkey/register/begin', payload, {
        skipAuth: true,
        skipAuthRedirect: true
      } as any)

      const data = handleApiResponse(response)

      // Transform server options to WebAuthn API format
      // Backend returns the options object directly, not wrapped in publicKey
      return {
        options: transformCreationOptions(data.options),
        sessionId: data.session_id
      }
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to start passkey registration'
      throw new Error(message)
    }
  }

  /**
   * Create credential using WebAuthn API
   */
  async createCredential(
    options: PublicKeyCredentialCreationOptions
  ): Promise<PublicKeyCredential> {
    if (!this.isSupported()) {
      throw new Error('WebAuthn is not supported in this browser')
    }

    try {
      const credential = (await navigator.credentials.create({
        publicKey: options
      })) as PublicKeyCredential | null

      if (!credential) {
        throw new Error('Credential creation was cancelled')
      }

      return credential
    } catch (error: any) {
      // Handle specific WebAuthn errors
      if (error.name === 'NotAllowedError') {
        throw new Error(
          'Passkey registration was cancelled or timed out. Please try again.'
        )
      } else if (error.name === 'InvalidStateError') {
        throw new Error(
          'A passkey already exists for this account on this device.'
        )
      } else if (error.name === 'NotSupportedError') {
        throw new Error('This device does not support passkey authentication.')
      }
      throw error
    }
  }

  /**
   * Complete passkey registration
   */
  async finishRegistration(
    sessionId: string,
    credential: PublicKeyCredential,
    credentialName: string,
    userId: string,
    tenantId: string
  ): Promise<{ credentialId: string; name: string; createdAt: string }> {
    try {
      const payload = {
        session_id: sessionId,
        credential_response: serializeCreationCredential(credential),
        credential_name: credentialName,
        user_id: userId,
        tenant_id: tenantId
      }

      const response = await this.client.post<
        ApiResponse<{
          credential_id: string
          name: string
          created_at: string
        }>
      >('/auth/passkey/register/finish', payload, {
        skipAuth: true,
        skipAuthRedirect: true
      } as any)

      const data = handleApiResponse(response)

      return {
        credentialId: data.credential_id,
        name: data.name,
        createdAt: data.created_at
      }
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to complete passkey registration'
      throw new Error(message)
    }
  }

  /**
   * Begin passkey registration for authenticated users (not invitation flow)
   * User info is extracted from JWT token on the server side
   */
  async beginAuthenticatedRegistration(): Promise<PasskeyRegistrationOptions> {
    try {
      const response = await this.client.post<
        ApiResponse<{ options: any; session_id: string }>
      >('/auth/passkey/register/authenticated/begin', {}, {
        skipAuthRedirect: true  // Don't auto-redirect to login on auth errors
      } as any)

      const data = handleApiResponse(response)

      // The backend returns options wrapped in a CredentialCreation struct
      // which has the WebAuthn options inside a 'publicKey' field
      const rawOptions = data.options
      const serverOptions = rawOptions.publicKey || rawOptions

      return {
        options: transformCreationOptions(serverOptions),
        sessionId: data.session_id
      }
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to start passkey registration'
      throw new Error(message)
    }
  }

  /**
   * Complete passkey registration for authenticated users
   */
  async finishAuthenticatedRegistration(
    sessionId: string,
    credential: PublicKeyCredential,
    credentialName?: string
  ): Promise<{ credentialId: string; name: string; createdAt: string }> {
    try {
      const serializedCredential = serializeCreationCredential(credential)
      console.log('[PasskeyService] finishAuthenticatedRegistration - session_id:', sessionId)
      console.log('[PasskeyService] finishAuthenticatedRegistration - credential_name:', credentialName)
      console.log('[PasskeyService] finishAuthenticatedRegistration - credential_response length:', serializedCredential.length)

      const payload: {
        session_id: string
        credential_response: string
        credential_name?: string
      } = {
        session_id: sessionId,
        credential_response: serializedCredential
      }

      if (credentialName) {
        payload.credential_name = credentialName
      }

      console.log('[PasskeyService] Sending finish request to server...')
      const response = await this.client.post<
        ApiResponse<{
          credential_id: string
          name: string
          created_at: string
        }>
      >('/auth/passkey/register/authenticated/finish', payload, {
        skipAuthRedirect: true  // Don't auto-redirect to login on auth errors
      } as any)

      console.log('[PasskeyService] Server response status:', response.status)
      console.log('[PasskeyService] Server response data:', response.data)

      const data = handleApiResponse(response)

      console.log('[PasskeyService] Parsed response data:', data)

      return {
        credentialId: data.credential_id,
        name: data.name,
        createdAt: data.created_at
      }
    } catch (error: any) {
      console.error('[PasskeyService] finishAuthenticatedRegistration error:', error)
      console.error('[PasskeyService] Error response:', error.response?.data)
      console.error('[PasskeyService] Error status:', error.response?.status)
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to complete passkey registration'
      throw new Error(message)
    }
  }

  /**
   * Begin passkey login
   */
  async beginLogin(request: BeginLoginRequest): Promise<PasskeyLoginOptions> {
    try {
      const payload = {
        email: request.email,
        tenant_id: request.tenantId
      }

      const response = await this.client.post<
        ApiResponse<{ options: any; session_id: string }>
      >('/auth/passkey/login/begin', payload, {
        skipAuth: true,
        skipAuthRedirect: true
      } as any)

      const data = handleApiResponse(response)

      // Transform server options to WebAuthn API format
      // Backend returns options wrapped in publicKey: { options: { publicKey: { challenge, ... } } }
      const serverOptions = data.options?.publicKey || data.options
      return {
        options: transformRequestOptions(serverOptions),
        sessionId: data.session_id
      }
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to start passkey login'
      throw new Error(message)
    }
  }

  /**
   * Get assertion using WebAuthn API
   */
  async getAssertion(
    options: PublicKeyCredentialRequestOptions
  ): Promise<PublicKeyCredential> {
    if (!this.isSupported()) {
      throw new Error('WebAuthn is not supported in this browser')
    }

    try {
      const credential = (await navigator.credentials.get({
        publicKey: options
      })) as PublicKeyCredential | null

      if (!credential) {
        throw new Error('Passkey login was cancelled')
      }

      return credential
    } catch (error: any) {
      // Handle specific WebAuthn errors
      if (error.name === 'NotAllowedError') {
        throw new Error(
          'Passkey login was cancelled or timed out. Please try again.'
        )
      } else if (error.name === 'SecurityError') {
        throw new Error(
          'Security error during passkey authentication. Please ensure you are using a secure connection.'
        )
      }
      throw error
    }
  }

  /**
   * Complete passkey login and get tokens
   */
  async finishLogin(
    sessionId: string,
    credential: PublicKeyCredential
  ): Promise<PasskeyAuthResponse> {
    try {
      const payload = {
        session_id: sessionId,
        credential_response: serializeAssertionCredential(credential)
      }

      const response = await this.client.post<ApiResponse<any>>(
        '/auth/passkey/login/finish',
        payload,
        {
          skipAuth: true,
          skipAuthRedirect: true
        } as any
      )

      const rawData = handleApiResponse(response)

      // Transform backend snake_case response to frontend camelCase format
      const data: PasskeyAuthResponse = {
        accessToken: rawData.access_token || rawData.accessToken,
        refreshToken: rawData.refresh_token || rawData.refreshToken,
        user: rawData.user,
        expiresIn: rawData.expires_in || rawData.expiresIn,
        tenantName: rawData.user?.tenant_name || ''
      }

      // Store authentication tokens
      if (data.accessToken) {
        localStorage.setItem('maagi_access_token', data.accessToken)
        localStorage.setItem('token', data.accessToken) // Legacy compatibility
      }

      if (data.refreshToken) {
        localStorage.setItem('maagi_refresh_token', data.refreshToken)
        localStorage.setItem('refreshToken', data.refreshToken) // Legacy compatibility
      }

      if (data.user) {
        localStorage.setItem('maagi_user_data', JSON.stringify(data.user))
      }

      return data
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to complete passkey login'
      throw new Error(message)
    }
  }

  /**
   * Full registration flow helper
   * Combines beginRegistration, createCredential, and finishRegistration
   */
  async registerPasskey(
    request: BeginRegistrationRequest,
    credentialName: string,
    userId: string,
    tenantId: string
  ): Promise<{ credentialId: string; name: string; createdAt: string }> {
    // Step 1: Begin registration and get options
    const { options, sessionId } = await this.beginRegistration(request)

    // Step 2: Create credential using browser WebAuthn API
    const credential = await this.createCredential(options)

    // Step 3: Complete registration with server
    return await this.finishRegistration(
      sessionId,
      credential,
      credentialName,
      userId,
      tenantId
    )
  }

  /**
   * Full login flow helper
   * Combines beginLogin, getAssertion, and finishLogin
   */
  async loginWithPasskey(
    request: BeginLoginRequest
  ): Promise<PasskeyAuthResponse> {
    // Step 1: Begin login and get options
    const { options, sessionId } = await this.beginLogin(request)

    // Step 2: Get assertion using browser WebAuthn API
    const credential = await this.getAssertion(options)

    // Step 3: Complete login with server
    return await this.finishLogin(sessionId, credential)
  }

  /**
   * Get user's registered passkey credentials
   */
  async getCredentials(): Promise<PasskeyCredential[]> {
    try {
      const response = await this.client.get<
        ApiResponse<
          Array<{
            id: string
            name: string
            created_at: string
            last_used_at?: string
            is_active: boolean
          }>
        >
      >('/auth/passkey/credentials', {
        skipAuthRedirect: true  // Don't auto-redirect to login on auth errors
      } as any)

      const data = handleApiResponse(response)

      // Transform snake_case to camelCase
      return data.map((cred) => ({
        id: cred.id,
        name: cred.name,
        createdAt: cred.created_at,
        lastUsedAt: cred.last_used_at,
        isActive: cred.is_active
      }))
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to fetch credentials'
      throw new Error(message)
    }
  }

  /**
   * Delete a passkey credential
   */
  async deleteCredential(credentialId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/auth/passkey/credentials/${credentialId}`,
        {
          skipAuthRedirect: true  // Don't auto-redirect to login on auth errors
        } as any
      )

      handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to delete credential'
      throw new Error(message)
    }
  }

  /**
   * Rename a passkey credential
   */
  async renameCredential(credentialId: string, newName: string): Promise<void> {
    try {
      const response = await this.client.put<ApiResponse<void>>(
        `/auth/passkey/credentials/${credentialId}`,
        { name: newName },
        {
          skipAuthRedirect: true  // Don't auto-redirect to login on auth errors
        } as any
      )

      handleApiResponse(response)
    } catch (error: any) {
      const message =
        error.response?.data?.message ||
        error.message ||
        'Failed to rename credential'
      throw new Error(message)
    }
  }
}

export const passkeyService = new PasskeyService()
