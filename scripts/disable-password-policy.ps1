# scripts/disable-password-policy.ps1
# CI-ONLY. Do NOT run this on a real machine you care about.
#
# Why this exists: the user-creation integration test creates an account with
# an EMPTY password. Windows' default local security policy rejects empty
# passwords (password complexity / minimum length). This script relaxes those
# two policies via secedit so the CI runner can create the test account.
#
# It has nothing to do with "password never expires" (that is set per-account
# via UF_DONT_EXPIRE_PASSWD in cmd/user/main.go). It is invoked exclusively by
# `make disable-password-policy` in the GitHub Actions build, never by the
# end-user bootstrap scripts (user.ps1 / provisioner.ps1).
secedit /export /cfg sec.cfg
(Get-Content sec.cfg) -replace 'PasswordComplexity = 1', 'PasswordComplexity = 0' -replace 'MinimumPasswordLength = \d+', 'MinimumPasswordLength = 0' | Set-Content sec.cfg
secedit /configure /db secedit.sdb /cfg sec.cfg /areas SECURITYPOLICY
Remove-Item sec.cfg -Force -ErrorAction SilentlyContinue
