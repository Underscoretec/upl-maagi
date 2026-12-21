/**
 * OTP Authentication Service
 * Handles SMS OTP-based authentication for unified login UX
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { LoginResponse } from '@/types/auth'

// Types for OTP API
export type OTPPurpose = 'login' | 'verification' | 'password_reset'

export interface SendOTPRequest {
  phone_number: string
  purpose?: OTPPurpose
}

export interface SendOTPResponse {
  session_id: string
  expires_in: number
  resend_cooldown: number
  attempts_allowed: number
}

export interface VerifyOTPRequest {
  session_id: string
  code: string
  /** The account chosen when several accounts share the phone number. */
  user_id?: string
}

/** One account a person can sign in to with a phone number several accounts share. */
export interface PhoneAccountOption {
  user_id: string
  first_name: string
  last_name: string
  tenant_id: string
  tenant_name: string
  user_role?: string
  user_role_slug?: string
}

export interface VerifyOTPResponse {
  success: boolean
  user?: any
  access_token?: string
  refresh_token?: string
  expires_in?: number
  attempts_remaining?: number
  message?: string
}

export interface ResendOTPRequest {
  session_id: string
}

// Frontend-friendly response types
export interface OTPSession {
  sessionId: string
  expiresIn: number
  resendCooldown: number
  attemptsAllowed: number
  phoneNumber: string
  sentAt: Date
}

export interface OTPVerificationResult {
  success: boolean
  user?: LoginResponse['user']
  accessToken?: string
  refreshToken?: string
  expiresIn?: number
  attemptsRemaining?: number
  message?: string
  tenantName?: string
  /** Set when the code is right and several accounts share the phone: choose one. */
  accounts?: PhoneAccountOption[]
  /** The backend's error code when the code is right but no account can sign in. */
  errorCode?: string
}

/** Error codes for a correct code that opens no account; the form localizes them. */
const SIGN_IN_REFUSED_CODES = [
  'no_account_for_phone',
  'account_inactive',
  'tenant_suspended',
  'tenant_inactive',
  'phone_sign_in_unavailable',
  'portal_not_available'
]

class OTPService {
  private client: AxiosInstance
  private currentSession: OTPSession | null = null

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get the current OTP session
   */
  getSession(): OTPSession | null {
    return this.currentSession
  }

  /**
   * Clear the current session
   */
  clearSession(): void {
    this.currentSession = null
  }

  /**
   * Check if resend is allowed based on cooldown
   */
  canResend(): boolean {
    if (!this.currentSession) return false

    const elapsed = (Date.now() - this.currentSession.sentAt.getTime()) / 1000
    return elapsed >= this.currentSession.resendCooldown
  }

  /**
   * Get seconds remaining until resend is allowed
   */
  getResendCooldownRemaining(): number {
    if (!this.currentSession) return 0

    const elapsed = (Date.now() - this.currentSession.sentAt.getTime()) / 1000
    const remaining = this.currentSession.resendCooldown - elapsed

    return Math.max(0, Math.ceil(remaining))
  }

  /**
   * Get seconds remaining until OTP expires
   */
  getExpiryRemaining(): number {
    if (!this.currentSession) return 0

    const elapsed = (Date.now() - this.currentSession.sentAt.getTime()) / 1000
    const remaining = this.currentSession.expiresIn - elapsed

    return Math.max(0, Math.ceil(remaining))
  }

  /**
   * Check if the current session is expired
   */
  isExpired(): boolean {
    return this.getExpiryRemaining() === 0
  }

  /**
   * Send OTP to phone number
   */
  async sendOTP(phoneNumber: string, purpose: OTPPurpose = 'login'): Promise<OTPSession> {
    try {
      const response = await this.client.post<ApiResponse<SendOTPResponse>>(
        '/auth/otp/send',
        {
          phone_number: phoneNumber,
          purpose
        } as SendOTPRequest,
        {
          skipAuth: true,
          skipAuthRedirect: true
        } as any
      )

      const data = handleApiResponse(response)

      // Create session object
      this.currentSession = {
        sessionId: data.session_id,
        expiresIn: data.expires_in,
        resendCooldown: data.resend_cooldown,
        attemptsAllowed: data.attempts_allowed,
        phoneNumber,
        sentAt: new Date()
      }

      return this.currentSession
    } catch (error: any) {
      // Transform error for better UX
      const message = error.response?.data?.message || error.message
      const code = error.response?.data?.code

      if (code === 'RATE_LIMITED') {
        throw new Error('Too many requests. Please try again in a few minutes.')
      } else if (code === 'COOLDOWN_ACTIVE') {
        throw new Error('Please wait before requesting another code.')
      } else if (code === 'VALIDATION_ERROR') {
        throw new Error(message || 'Invalid phone number format.')
      }

      throw new Error(message || 'Failed to send verification code')
    }
  }

  /**
   * Verify OTP code
   */
  async verifyOTP(code: string, userId?: string): Promise<OTPVerificationResult> {
    if (!this.currentSession) {
      throw new Error('No active OTP session. Please request a new code.')
    }

    try {
      const response = await this.client.post<ApiResponse<VerifyOTPResponse>>(
        '/auth/otp/verify',
        {
          session_id: this.currentSession.sessionId,
          code,
          ...(userId ? { user_id: userId } : {})
        } as VerifyOTPRequest,
        {
          skipAuth: true,
          skipAuthRedirect: true
        } as any
      )

      const data = handleApiResponse(response)

      // If verification was successful with auth tokens, store them
      if (data.success && data.access_token) {
        localStorage.setItem('maagi_access_token', data.access_token)
        localStorage.setItem('token', data.access_token) // Legacy compatibility

        if (data.refresh_token) {
          localStorage.setItem('maagi_refresh_token', data.refresh_token)
          localStorage.setItem('refreshToken', data.refresh_token)
        }

        if (data.user) {
          localStorage.setItem('maagi_user_data', JSON.stringify(data.user))
        }

        // Clear the session after successful verification
        this.clearSession()
      }

      return {
        success: data.success,
        user: data.user,
        accessToken: data.access_token,
        refreshToken: data.refresh_token,
        expiresIn: data.expires_in,
        attemptsRemaining: data.attempts_remaining,
        message: data.message,
        tenantName: data.user?.tenant_name || ''
      }
    } catch (error: any) {
      // Handle verification failure responses (not errors)
      const responseData = error.response?.data

      if (responseData?.code === 'VERIFICATION_FAILED') {
        return {
          success: false,
          attemptsRemaining: responseData.details?.attempts_remaining,
          message: responseData.message || 'Invalid verification code'
        }
      }

      if (responseData?.code === 'account_selection_required') {
        return {
          success: false,
          accounts: responseData.details?.accounts ?? []
        }
      }

      if (SIGN_IN_REFUSED_CODES.includes(responseData?.code)) {
        return {
          success: false,
          errorCode: responseData.code,
          message: responseData.message
        }
      }

      throw new Error(error.message || 'Failed to verify code')
    }
  }

  /**
   * Resend OTP for current session
   */
  async resendOTP(): Promise<OTPSession> {
    if (!this.currentSession) {
      throw new Error('No active OTP session. Please start a new verification.')
    }

    if (!this.canResend()) {
      const remaining = this.getResendCooldownRemaining()
      throw new Error(`Please wait ${remaining} seconds before requesting a new code.`)
    }

    try {
      const response = await this.client.post<ApiResponse<SendOTPResponse>>(
        '/auth/otp/resend',
        {
          session_id: this.currentSession.sessionId
        } as ResendOTPRequest,
        {
          skipAuth: true,
          skipAuthRedirect: true
        } as any
      )

      const data = handleApiResponse(response)

      // Update session with new data
      this.currentSession = {
        sessionId: data.session_id,
        expiresIn: data.expires_in,
        resendCooldown: data.resend_cooldown,
        attemptsAllowed: data.attempts_allowed,
        phoneNumber: this.currentSession.phoneNumber,
        sentAt: new Date()
      }

      return this.currentSession
    } catch (error: any) {
      const message = error.response?.data?.message || error.message
      const code = error.response?.data?.code

      if (code === 'SESSION_NOT_FOUND') {
        this.clearSession()
        throw new Error('Session expired. Please start a new verification.')
      } else if (code === 'RATE_LIMITED') {
        throw new Error('Too many requests. Please try again later.')
      } else if (code === 'COOLDOWN_ACTIVE') {
        throw new Error('Please wait before requesting another code.')
      }

      throw new Error(message || 'Failed to resend code')
    }
  }

  /**
   * Format OTP code for display (add space in middle)
   */
  formatCode(code: string): string {
    if (code.length === 6) {
      return `${code.slice(0, 3)} ${code.slice(3)}`
    }
    return code
  }

  /**
   * Validate OTP code format
   */
  validateCode(code: string): boolean {
    // Remove spaces and check if 6 digits
    const cleaned = code.replace(/\s/g, '')
    return /^\d{6}$/.test(cleaned)
  }

  /**
   * Clean OTP code (remove spaces, non-digits)
   */
  cleanCode(code: string): string {
    return code.replace(/\D/g, '').slice(0, 6)
  }
}

export const otpService = new OTPService()
