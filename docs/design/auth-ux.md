# AuthN Improvements

# Unified Identifier Authentication UX

## Overview

This design uses a **single identifier entry point** (email or phone) followed by **backend-driven method selection**.
It supports:

- Email + password
- Email magic links
- Phone (SMS OTP)
- Passkeys (WebAuthn)

This design minimizes user confusion and maximizes future extensibility.

---

## 1. Core UX Principles

- One input: **email or phone**
- Backend determines available auth methods
- Passkeys are always visible and encouraged
- Fallbacks are always present
- No dead ends

---

## 2. Screen Flow

### Screen 1 – Identify User

**Purpose**

- Identify the user
- Discover available auth methods

**UI**

```
Sign in

Email or phone number
[ serge@example.com ]

[ Continue ]

──────── or ────────
[ 🔑 Use a passkey ]

New here? Create account

```


---

### Screen 2 – Password + Magic Link

**Purpose**

- Primary password login
- Offer passwordless fallback

**UI**

```
Welcome back, Serge

Password
[ •••••••• ]

[ Sign in ]

──────── or ────────
[ ✉️ Email me a magic link ]
[ 🔑 Use a passkey ]

```

---

### Screen 3 – Magic Link Sent

**Purpose**

- Confirm email delivery
- Prevent user confusion

**UI**

```
📬 Check your email

We sent a secure sign-in link to:
serge@example.com

Link expires in 10 minutes

[ Open email app ]

Resend link in 0:30

──────── or ────────
[ Use password ]
[ Use passkey ]

```

---

### Screen 4 – Magic Link Verification

**Success**

- Automatically signs user in
- Redirects to app
- Shows success toast

**Failure (Expired / Used)**

```
This link has expired.

[ Send a new magic link ]
[ Use password ]

```

---

### Screen 5 – Phone (SMS OTP)

**UI**

```
Verify your phone

We sent a 6-digit code to:
+1 415 ••• ••••

[ _ _ _ _ _ _ ]

[ Verify ]

Resend code in 0:30

```

---

### Screen 6 – Passkey Prompt

**UI**

```
Sign in with passkey

Use your device to continue

🔐 Face ID / Touch ID / PIN

```

Uses native OS UI for verification.

---

## 3. Error & Recovery UX

### Expired Magic Link

- Clear explanation
- Immediate recovery

### Rate Limiting

```
Too many attempts.
Try again in 15 minutes.

```

### Unsupported Passkey

```
Passkey not available on this device.

```

Fallbacks always shown.

---

## 4. Security UX Patterns

- Never reveal account existence
- Always explain failures in human language
- Encourage passkeys without forcing
- Step-up auth for sensitive actions

---

## 5. Why This Design Works

- Minimal UI
- Enterprise-grade security
- Easy to extend (SSO, OAuth, Passkeys)
- Consistent mental model across devices

---

## Recommendation

This design should be the **default authentication experience** for modern SaaS applications.
Passwords and SMS become fallback mechanisms over time, while passkeys and magic links lead.