package modules

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/infrastructure/gateways"
	sharedDomain "maagi/internal/shared/domain"
)

// momo_mock_checkout.go — dev-only mock provider "hosted checkout" pages.
//
// The mock Wave/Orange gateways return a redirect_url that mimics a real
// provider's hosted-checkout URL, built from the tenant credential's base_url:
//
//	Wave:   <base_url>/c/<session-token>?amount=<minor>&currency=<code>&ref=<our-ref>
//	Orange: <base_url>/webpayment/<pay-token>?amount=<minor>&currency=<code>&ref=<our-ref>
//
// In dev the base_url points at this API, so we serve an actual page there —
// otherwise window.location -> redirect_url is a dead 404. This gives the renter
// a real provider-like page and sends them back into the app.
//
// Settlement is DEFERRED to the renter's action, matching real Wave/Orange: the
// mock gateway arms the settling webhook at initiation (keyed by the checkout
// session token), the page's "Pay" button hits .../confirm which fires it, and
// "Cancel" hits .../cancel which drops it — so an abandoned checkout no longer
// settles. The confirm/cancel routes carry no auth (dev-only, no real money) and
// act solely on the armed mock callback for that token.
//
// PI-SPI (no hosted checkout) gets a mock "banking app" page at
// <base_url>/pispi-app/<txId> where the payer approves or declines the request.
//
// Registered only when MOMO_MOCK_PROVIDERS is non-empty (mock mode). Real
// providers host their own pages, so these routes never exist in prod.

// registerMockCheckoutPages mounts the mock hosted-checkout pages on the root
// engine. frontendBaseURL is where the page returns the browser to after the
// (mock) payment — the renter portal, which resolves the pending payment id from
// localStorage and lands on the status page.
func registerMockCheckoutPages(r *gin.Engine, frontendBaseURL string) {
	returnURL := strings.TrimRight(frontendBaseURL, "/") + "/renter/payments/return"
	// returnFor honours a return page carried by the checkout (a payment link's
	// page) only when it is on the frontend, so the mock is never an open redirect.
	returnFor := func(c *gin.Context) string {
		r := c.Query("return")
		if r != "" && strings.HasPrefix(r, strings.TrimRight(frontendBaseURL, "/")+"/") {
			return r
		}
		return returnURL
	}

	render := func(pathPrefix string) gin.HandlerFunc {
		return func(c *gin.Context) {
			token := c.Param("token")
			provider := "Mobile Money"
			switch {
			case strings.HasPrefix(token, "OM"):
				provider = "Orange Money"
			case strings.HasPrefix(token, "cos"):
				provider = "Wave"
			}
			outcome := "approved"
			switch {
			case strings.Contains(token, "decline"):
				outcome = "declined"
			case strings.Contains(token, "timeout"):
				outcome = "pending"
			}
			amount := formatMockAmount(c.Query("amount"), c.Query("currency"))
			ref := c.Query("ref")
			// Buttons act on THIS session's token: Pay fires the armed settlement
			// webhook then returns; Cancel drops it and returns with a cancelled
			// marker so the return page never shows a false success.
			base := pathPrefix + "/" + token
			confirmURL := base + "/confirm"
			cancelURL := base + "/cancel"
			if r := c.Query("return"); r != "" {
				confirmURL += "?return=" + url.QueryEscape(r)
				cancelURL += "?return=" + url.QueryEscape(r)
			}
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.String(http.StatusOK, mockCheckoutHTML(provider, outcome, confirmURL, cancelURL, amount, ref))
		}
	}

	// "Pay": fire the deferred settlement webhook armed by the mock gateway, then
	// send the browser back to the renter portal (which polls to completed).
	confirm := func(c *gin.Context) {
		gateways.FireMockConfirmation(c.Param("token"))
		c.Redirect(http.StatusFound, returnFor(c))
	}
	// "Cancel": drop the armed settlement so it never settles, and return with a
	// cancelled marker the portal renders as an abandoned payment.
	cancel := func(c *gin.Context) {
		gateways.DropMockConfirmation(c.Param("token"))
		target := returnFor(c)
		if strings.Contains(target, "?") {
			target += "&status=cancelled"
		} else {
			target += "?status=cancelled"
		}
		c.Redirect(http.StatusFound, target)
	}

	r.GET("/webpayment/:token", render("/webpayment")) // Orange Money mock
	r.GET("/webpayment/:token/confirm", confirm)
	r.GET("/webpayment/:token/cancel", cancel)
	r.GET("/c/:token", render("/c")) // Wave mock
	r.GET("/c/:token/confirm", confirm)
	r.GET("/c/:token/cancel", cancel)

	// PI-SPI mock: the payer's banking app, where a request to pay is approved or
	// declined. There is no redirect back: the portal tab already polls the payment.
	pispiBase := gateways.MockPISPIApprovalPath
	r.GET(pispiBase+"/:token", func(c *gin.Context) {
		token := c.Param("token")
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, mockPISPIApprovalHTML(
			formatMockAmount(c.Query("amount"), c.Query("currency")), token,
			pispiBase+"/"+token+"/approve", pispiBase+"/"+token+"/decline", ""))
	})
	pispiAnswer := func(approve bool) gin.HandlerFunc {
		return func(c *gin.Context) {
			token := c.Param("token")
			outcome := "Approved. You can go back to MAAGI."
			if !approve {
				outcome = "Declined. You can go back to MAAGI."
			}
			if !gateways.ConfirmMockPISPI(token, approve) {
				outcome = "This request was already answered or has expired."
			}
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.String(http.StatusOK, mockPISPIApprovalHTML("", token, "", "", outcome))
		}
	}
	r.GET(pispiBase+"/:token/approve", pispiAnswer(true))
	r.GET(pispiBase+"/:token/decline", pispiAnswer(false))
}

// mockPISPIApprovalHTML renders the mock banking-app screen for a PI-SPI request
// to pay: the request with Approve / Decline links, or (outcome != "") the result.
func mockPISPIApprovalHTML(amount, ref, approveURL, declineURL, outcome string) string {
	esc := html.EscapeString
	body := fmt.Sprintf(`<p class="label">Payment request from your agency</p>
     <div class="amount">%s</div>
     <div class="row"><span>Reference</span><span>%s</span></div>
     <a class="btn approve" id="approveBtn" href="%s">Approve</a>
     <a class="btn decline" id="declineBtn" href="%s">Decline</a>`,
		esc(amount), esc(ref), esc(approveURL), esc(declineURL))
	if outcome != "" {
		body = fmt.Sprintf(`<p class="outcome" id="outcome">%s</p>
     <div class="row"><span>Reference</span><span>%s</span></div>`, esc(outcome), esc(ref))
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Banking app — PI-SPI request</title>
<style>
 *{box-sizing:border-box}
 body{font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:#e9eef4;margin:0;display:flex;min-height:100vh;align-items:center;justify-content:center;padding:16px}
 .card{background:#fff;border-radius:16px;max-width:380px;width:100%;box-shadow:0 8px 30px rgba(0,0,0,.12);overflow:hidden}
 .header{background:#0b3d6b;color:#fff;padding:18px 22px;font-weight:700}
 .header small{display:block;font-weight:400;opacity:.8;font-size:12px;margin-top:2px}
 .body{padding:22px}
 .label{margin:0 0 4px;color:#64748b;font-size:13px}
 .amount{font-size:32px;font-weight:700;color:#0f172a;margin-bottom:12px}
 .row{display:flex;justify-content:space-between;font-size:13px;color:#475569;padding:8px 0;border-top:1px solid #f1f5f9}
 .row span:last-child{color:#0f172a;font-weight:500;word-break:break-all;margin-left:12px}
 .btn{display:block;text-align:center;text-decoration:none;border-radius:10px;padding:13px;font-weight:700;margin-top:12px}
 .approve{background:#0b3d6b;color:#fff}
 .decline{background:#fff;color:#b91c1c;border:1px solid #fecaca}
 .outcome{font-size:16px;font-weight:600;color:#0f172a}
 .tag{display:block;text-align:center;font-size:10px;letter-spacing:.08em;text-transform:uppercase;color:#94a3b8;margin-top:18px}
</style></head><body>
 <div class="card">
   <div class="header">Your banking app<small>PI-SPI instant payment</small></div>
   <div class="body">
     ` + body + `
     <span class="tag">Sandbox — no real payment is processed</span>
   </div>
 </div>
</body></html>`
}

// formatMockAmount renders the amount+currency query params (minor units, ISO
// 4217 code) into a human string, e.g. "5000 XOF" or "50.00 USD". Empty/invalid
// params (e.g. a hand-built launch URL missing them) degrade to "".
func formatMockAmount(amountParam, currency string) string {
	if amountParam == "" || currency == "" {
		return ""
	}
	minor, err := strconv.ParseInt(amountParam, 10, 64)
	if err != nil {
		return ""
	}
	return sharedDomain.Money{Amount: minor, Currency: strings.ToUpper(currency)}.String()
}

// providerBrand carries the light provider-specific styling used to make the
// mock page resemble the real provider's hosted checkout.
type providerBrand struct {
	accent    string // primary brand color
	accentDk  string // darker shade, for hover/gradient
	onAccent  string // text color that reads on the accent background
	shortName string // shown in the header lockup
}

func brandFor(provider string) providerBrand {
	switch provider {
	case "Wave":
		return providerBrand{accent: "#1DC8DA", accentDk: "#0FA7B8", onAccent: "#062b30", shortName: "Wave"}
	case "Orange Money":
		return providerBrand{accent: "#FF7900", accentDk: "#E56A00", onAccent: "#2b1400", shortName: "Orange Money"}
	default:
		return providerBrand{accent: "#334155", accentDk: "#1e293b", onAccent: "#ffffff", shortName: provider}
	}
}

// outcomeBadge renders the outcome badge markup shown once the (simulated)
// payment resolves. Values are static, provider-independent copy — no
// interpolated user input, so no escaping is needed here.
func outcomeBadge(outcome string) (label, icon, color string) {
	switch outcome {
	case "declined":
		return "Payment declined", "&#10005;", "#b91c1c"
	case "pending":
		return "Awaiting confirmation", "&hellip;", "#b45309"
	default:
		return "Payment approved", "&#10003;", "#15803d"
	}
}

// mockCheckoutHTML renders a self-contained, provider-branded mock checkout
// page. No external assets (fonts/scripts/styles) so it works with no network
// access and no CSP allowances beyond inline styles. All interpolated values
// are HTML-escaped.
func mockCheckoutHTML(provider, outcome, confirmURL, cancelURL, amount, ref string) string {
	esc := html.EscapeString
	brand := brandFor(provider)
	label, icon, color := outcomeBadge(outcome)

	payLabel := "Pay"
	if amount != "" {
		payLabel = "Pay " + amount
	}

	amountBlock := ""
	if amount != "" {
		amountBlock = fmt.Sprintf(`<div class="amount">%s</div>`, esc(amount))
	}
	refBlock := ""
	if ref != "" {
		refBlock = fmt.Sprintf(`<div class="row"><span>Reference</span><span>%s</span></div>`, esc(ref))
	}

	return fmt.Sprintf(`<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s — Checkout</title>
<style>
 :root{--accent:%s;--accent-dk:%s;--on-accent:%s}
 *{box-sizing:border-box}
 body{font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:#eef1f5;margin:0;display:flex;min-height:100vh;align-items:center;justify-content:center;padding:16px}
 .card{background:#fff;border-radius:16px;max-width:400px;width:100%%;box-shadow:0 8px 30px rgba(0,0,0,.12);overflow:hidden}
 .header{background:linear-gradient(135deg,var(--accent),var(--accent-dk));color:var(--on-accent);padding:22px 24px;display:flex;align-items:center;gap:10px}
 .logo{width:34px;height:34px;border-radius:9px;background:rgba(255,255,255,.35);display:flex;align-items:center;justify-content:center;font-weight:700;font-size:15px}
 .brand-name{font-weight:700;font-size:17px}
 .brand-sub{font-size:11px;opacity:.85;margin-top:1px}
 .body{padding:24px}
 .merchant{font-size:12px;color:#64748b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:4px}
 .amount{font-size:34px;font-weight:700;color:#0f172a;margin-bottom:16px}
 .row{display:flex;justify-content:space-between;font-size:13px;color:#475569;padding:8px 0;border-top:1px solid #f1f5f9}
 .row span:last-child{color:#0f172a;font-weight:500;word-break:break-all;text-align:right;margin-left:12px}
 .actions{margin-top:22px}
 button.pay{width:100%%;background:var(--accent);color:var(--on-accent);border:0;border-radius:10px;padding:14px 16px;font-size:15px;font-weight:700;cursor:pointer}
 button.pay:active{background:var(--accent-dk)}
 button.pay:disabled{opacity:.7;cursor:default}
 a.cancel{display:block;text-align:center;color:#64748b;text-decoration:none;font-size:13px;margin-top:14px}
 .result{display:none;text-align:center;margin-top:18px;font-weight:600;font-size:15px}
 .result.show{display:block}
 .sandbox-tag{display:inline-block;font-size:10px;letter-spacing:.08em;text-transform:uppercase;color:#94a3b8;margin-top:18px;text-align:center;width:100%%}
</style></head><body>
 <div class="card">
   <div class="header">
     <div class="logo">%s</div>
     <div>
       <div class="brand-name">%s</div>
       <div class="brand-sub">Secure checkout</div>
     </div>
   </div>
   <div class="body">
     <div class="merchant">Pay MAAGI</div>
     %s
     %s
     <div class="actions" id="actions">
       <button class="pay" id="payBtn" type="button">%s</button>
       <a class="cancel" id="cancelLink" href="%s">Cancel and return to merchant</a>
     </div>
     <div class="result" id="result" style="color:%s">%s %s</div>
     <div class="sandbox-tag">Sandbox — no real payment is processed</div>
   </div>
 </div>
 <script>
   (function(){
     var target=%q;
     var btn=document.getElementById('payBtn');
     var actions=document.getElementById('actions');
     var result=document.getElementById('result');
     btn.addEventListener('click',function(){
       btn.disabled=true;
       btn.textContent='Processing…';
       setTimeout(function(){
         actions.style.display='none';
         result.className='result show';
         setTimeout(function(){ window.location.href=target; },900);
       },700);
     });
   })();
 </script>
</body></html>`,
		esc(provider),
		brand.accent, brand.accentDk, brand.onAccent,
		esc(brand.shortName[:1]),
		esc(brand.shortName),
		amountBlock,
		refBlock,
		esc(payLabel),
		esc(cancelURL),
		color, icon, esc(label),
		confirmURL,
	)
}
