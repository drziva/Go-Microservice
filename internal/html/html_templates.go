package templates

import "fmt"

func GenerateLinkAccountHTML(code string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:0;background:#f6f7f9;font-family:Arial,sans-serif;color:#111;">
    <div style="max-width:560px;margin:40px auto;background:#fff;border-radius:12px;padding:32px;border:1px solid #e5e7eb;">
      <h2 style="margin:0 0 16px;">Link your account</h2>

      <p style="font-size:15px;line-height:1.6;margin:0 0 20px;">
        We received a request to link this email address to your account.
      </p>

      <p style="font-size:15px;line-height:1.6;margin:0 0 12px;">
        Use this verification code: 
      </p>

      <div style="font-size:32px;font-weight:700;letter-spacing:8px;text-align:center;background:#f3f4f6;border-radius:10px;padding:18px;margin:20px 0;">
        %v
      </div>

      <p style="font-size:14px;line-height:1.6;color:#555;margin:0 0 20px;">
        This code expires in 15 minutes. If you did not request this, you can safely ignore this email.
      </p>

      <hr style="border:none;border-top:1px solid #e5e7eb;margin:24px 0;" />

      <p style="font-size:12px;color:#888;margin:0;">
        Do not share this code with anyone.
      </p>
    </div>
  </body>
</html>`, code)
}

func GenerateResetPasswordHTML(code string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:0;background:#f6f7f9;font-family:Arial,sans-serif;color:#111;">
    <div style="max-width:560px;margin:40px auto;background:#fff;border-radius:12px;padding:32px;border:1px solid #e5e7eb;">
      <h2 style="margin:0 0 16px;">Reset your password</h2>

      <p style="font-size:15px;line-height:1.6;margin:0 0 20px;">
        We received a request to reset your account password.
      </p>

      <p style="font-size:15px;line-height:1.6;margin:0 0 12px;">
        Use this verification code:
      </p>

      <div style="font-size:32px;font-weight:700;letter-spacing:8px;text-align:center;background:#f3f4f6;border-radius:10px;padding:18px;margin:20px 0;">
        %v
      </div>

      <p style="font-size:14px;line-height:1.6;color:#555;margin:0 0 20px;">
        This code expires in 15 minutes. If you did not request a password reset, you can safely ignore this email.
      </p>

      <hr style="border:none;border-top:1px solid #e5e7eb;margin:24px 0;" />

      <p style="font-size:12px;color:#888;margin:0;">
        Do not share this code with anyone.
      </p>
    </div>
  </body>
</html>`, code)
}

func GenerateVerifyEmailHTML(code string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:0;background:#f6f7f9;font-family:Arial,sans-serif;color:#111;">
    <div style="max-width:560px;margin:40px auto;background:#fff;border-radius:12px;padding:32px;border:1px solid #e5e7eb;">
      <h2 style="margin:0 0 16px;">Verify your email</h2>

      <p style="font-size:15px;line-height:1.6;margin:0 0 20px;">
        Please confirm your email address to continue using your account.
      </p>

      <p style="font-size:15px;line-height:1.6;margin:0 0 12px;">
        Use this verification code:
      </p>

      <div style="font-size:32px;font-weight:700;letter-spacing:8px;text-align:center;background:#f3f4f6;border-radius:10px;padding:18px;margin:20px 0;">
        %v
      </div>

      <p style="font-size:14px;line-height:1.6;color:#555;margin:0 0 20px;">
        This code expires in 15 minutes. If you did not create an account, you can safely ignore this email.
      </p>

      <hr style="border:none;border-top:1px solid #e5e7eb;margin:24px 0;" />

      <p style="font-size:12px;color:#888;margin:0;">
        Do not share this code with anyone.
      </p>
    </div>
  </body>
</html>`, code)
}
