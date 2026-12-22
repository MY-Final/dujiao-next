<template>
  <div class="relative flex min-h-screen flex-col overflow-hidden bg-background text-foreground">
    <!-- Soft ambient background -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
      <div class="absolute -top-40 left-1/2 h-[460px] w-[760px] -translate-x-1/2 rounded-full bg-primary/10 blur-3xl"></div>
      <div class="absolute -bottom-32 -right-24 h-80 w-80 rounded-full bg-warm/10 blur-3xl"></div>
      <div class="absolute -bottom-24 -left-24 h-72 w-72 rounded-full bg-info/10 blur-3xl"></div>
    </div>

    <div class="relative z-10 flex flex-1 items-center justify-center px-4 py-10 sm:px-6">
      <main class="grid w-full max-w-[920px] overflow-hidden rounded-[28px] border border-border/60 bg-card shadow-[0_30px_80px_-40px_rgba(0,0,0,0.35)] md:grid-cols-[1.05fr_0.95fr]">
        <!-- Brand panel -->
        <aside class="relative hidden overflow-hidden bg-gradient-to-br from-[#0a3a5c] via-[#123a6b] to-[#3b2a78] p-10 text-white md:flex md:flex-col">
          <div class="absolute inset-0 opacity-60" aria-hidden="true"
            style="background-image: radial-gradient(rgba(255,255,255,.14) 1px, transparent 1px); background-size: 26px 26px; mask-image: linear-gradient(145deg, rgba(0,0,0,.85), transparent 78%);"></div>
          <div class="absolute -right-24 -top-24 h-72 w-72 rounded-full border border-white/20 bg-white/10 blur-2xl" aria-hidden="true"></div>
          <div class="absolute -right-10 top-24 h-56 w-56 rounded-full border border-white/15" aria-hidden="true"></div>
          <div class="absolute -bottom-20 -left-16 h-64 w-64 rounded-full bg-primary/30 blur-3xl" aria-hidden="true"></div>

          <router-link to="/" class="relative z-10 flex w-fit items-center gap-2.5 transition-opacity hover:opacity-85">
            <img
              v-if="brandLogo"
              :src="brandLogo"
              :alt="brandSiteName"
              class="h-9 w-9 shrink-0 rounded-xl object-cover"
            />
            <span
              v-else
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-white text-sm font-bold text-[#123a6b]"
            >
              {{ brandInitial }}
            </span>
            <span class="truncate text-lg font-semibold tracking-tight">{{ brandSiteName }}</span>
          </router-link>

          <div class="relative z-10 my-auto py-10">
            <span class="inline-flex items-center rounded-full border border-white/25 bg-white/10 px-3 py-1 text-[11px] font-semibold tracking-[0.18em] text-white/85">
              {{ t('auth.login.showcaseTag') }}
            </span>
            <h2 class="mt-5 max-w-[15em] text-[30px] font-bold leading-[1.25] tracking-tight">
              {{ t('auth.login.showcaseTitle') }}
            </h2>
            <p class="mt-4 max-w-[22em] text-sm leading-relaxed text-white/75">
              {{ t('auth.login.showcaseDesc') }}
            </p>
            <ul class="mt-8 space-y-3.5 text-sm text-white/85">
              <li class="flex items-center gap-3">
                <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-white/15">
                  <Check class="h-3.5 w-3.5" aria-hidden="true" />
                </span>
                {{ t('auth.login.showcasePoint1') }}
              </li>
              <li class="flex items-center gap-3">
                <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-white/15">
                  <Check class="h-3.5 w-3.5" aria-hidden="true" />
                </span>
                {{ t('auth.login.showcasePoint2') }}
              </li>
              <li class="flex items-center gap-3">
                <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-white/15">
                  <Check class="h-3.5 w-3.5" aria-hidden="true" />
                </span>
                {{ t('auth.login.showcasePoint3') }}
              </li>
            </ul>
          </div>

          <p class="relative z-10 text-xs text-white/45">© {{ new Date().getFullYear() }} {{ brandSiteName }}</p>
        </aside>

        <!-- Form panel -->
        <section class="flex min-w-0 flex-col justify-center px-6 py-8 sm:px-9 sm:py-10">
          <router-link to="/" class="mb-8 flex w-fit items-center gap-2.5 md:hidden">
            <img
              v-if="brandLogo"
              :src="brandLogo"
              :alt="brandSiteName"
              class="h-8 w-8 shrink-0 rounded-xl object-cover"
            />
            <span
              v-else
              class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-primary via-indigo-500 to-violet-500 text-sm font-bold text-white"
            >
              {{ brandInitial }}
            </span>
            <span class="truncate text-lg font-semibold tracking-tight">{{ brandSiteName }}</span>
          </router-link>

          <div class="mb-7">
            <h1 class="text-2xl font-semibold tracking-tight">
              {{ step === 'totp' ? t('auth.login.totp.title') : t('auth.login.welcomeTitle') }}
            </h1>
            <p class="mt-2 text-sm leading-6 text-muted-foreground">
              {{ step === 'totp' ? t('auth.login.totp.subtitle') : t('auth.login.welcomeSubtitle') }}
            </p>
          </div>

          <form
            v-if="step === 'totp'"
            class="space-y-5"
            @submit.prevent="handleVerify2FA"
          >
            <div class="rounded-xl bg-secondary/70 px-4 py-2 text-center text-xs text-muted-foreground">
              {{ t('auth.login.totp.countdown', { seconds: challengeRemainingSeconds }) }}
            </div>

            <FormField
              v-if="totpMode === 'code'"
              :label="t('auth.login.totp.codeLabel')"
            >
              <template #default="{ id }">
                <Input
                  :id="id"
                  v-model="totpCode"
                  inputmode="numeric"
                  autocomplete="one-time-code"
                  maxlength="6"
                  class="h-11 rounded-xl text-center tracking-[0.4em]"
                  :placeholder="t('auth.login.totp.codePlaceholder')"
                />
              </template>
            </FormField>

            <FormField
              v-else
              :label="t('auth.login.totp.recoveryLabel')"
            >
              <template #default="{ id }">
                <Input
                  :id="id"
                  v-model="recoveryCode"
                  autocomplete="off"
                  class="h-11 rounded-xl"
                  :placeholder="t('auth.login.totp.recoveryPlaceholder')"
                />
              </template>
            </FormField>

            <div class="text-center">
              <Button
                type="button"
                variant="link"
                class="h-auto p-0 text-xs font-normal text-muted-foreground hover:text-foreground hover:no-underline"
                @click="totpMode = totpMode === 'code' ? 'recovery' : 'code'"
              >
                {{ totpMode === 'code' ? t('auth.login.totp.useRecovery') : t('auth.login.totp.useCode') }}
              </Button>
            </div>

            <Alert v-if="error" variant="destructive" class="text-center">
              <AlertDescription>{{ error }}</AlertDescription>
            </Alert>

            <Button type="submit" :disabled="userAuthStore.loading" class="h-11 w-full rounded-xl bg-foreground font-semibold text-background hover:bg-foreground/90">
              {{ userAuthStore.loading ? t('auth.login.totp.verifying') : t('auth.login.totp.submit') }}
            </Button>

            <div class="text-center">
              <Button
                type="button"
                variant="link"
                class="h-auto p-0 text-xs font-normal text-muted-foreground hover:text-foreground hover:no-underline"
                @click="cancel2FA"
              >
                {{ t('auth.login.totp.cancel') }}
              </Button>
            </div>
          </form>

          <form
            v-else
            class="space-y-5"
            @submit.prevent="handleLogin"
          >
            <FormField
              :label="t('auth.login.emailLabel')"
              :error="formValidation.getError('email')"
            >
              <template #default="{ id, hasError, describedBy }">
                <Input
                  :id="id"
                  v-model="email"
                  type="email"
                  required
                  class="h-11 rounded-xl"
                  :class="{ 'ring-2 ring-destructive/50': hasError }"
                  :aria-invalid="hasError"
                  :aria-describedby="describedBy"
                  :placeholder="t('auth.login.emailPlaceholder')"
                  @blur="formValidation.touchField('email', email)"
                />
              </template>
            </FormField>

            <FormField
              :label="t('auth.login.passwordLabel')"
              :error="formValidation.getError('password')"
            >
              <template #default="{ id, hasError, describedBy }">
                <div class="relative">
                  <Input
                    :id="id"
                    v-model="password"
                    :type="showPassword ? 'text' : 'password'"
                    required
                    class="h-11 rounded-xl pr-10"
                    :class="{ 'ring-2 ring-destructive/50': hasError }"
                    :aria-invalid="hasError"
                    :aria-describedby="describedBy"
                    :placeholder="t('auth.login.passwordPlaceholder')"
                    @blur="formValidation.touchField('password', password)"
                  />
                  <button
                    type="button"
                    class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground transition-colors"
                    :aria-label="showPassword ? t('auth.common.hidePassword') : t('auth.common.showPassword')"
                    @click="showPassword = !showPassword"
                  >
                    <EyeOff v-if="showPassword" class="h-4 w-4" aria-hidden="true" />
                    <Eye v-else class="h-4 w-4" aria-hidden="true" />
                  </button>
                </div>
              </template>
            </FormField>

            <div v-if="loginCaptchaEnabled">
              <label class="mb-2 flex items-center gap-1.5 text-[13px] font-medium text-muted-foreground">
                <ShieldCheck class="h-3.5 w-3.5 opacity-60" />
                {{ t('auth.common.captchaLabel') }}
              </label>
              <ImageCaptcha
                v-if="captchaProvider === 'image'"
                ref="imageCaptchaRef"
                v-model="captchaPayload"
                :disabled="userAuthStore.loading"
                @config-stale="handleCaptchaConfigStale"
              />
              <TurnstileCaptcha
                v-else-if="captchaProvider === 'turnstile'"
                ref="turnstileRef"
                v-model="turnstileToken"
                :site-key="turnstileSiteKey"
              />
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
              <label class="inline-flex items-center gap-2">
                <Checkbox v-model="rememberMe" />
                {{ t('auth.login.rememberMe') }}
              </label>
              <router-link
                v-if="emailVerificationEnabled"
                to="/auth/forgot"
                class="font-medium text-muted-foreground transition-colors hover:text-primary"
              >
                {{ t('auth.login.forgot') }}
              </router-link>
            </div>

            <Alert v-if="info" class="text-center border-success/40 text-success">
              <AlertDescription>{{ info }}</AlertDescription>
            </Alert>

            <Alert v-if="error" variant="destructive" class="text-center">
              <AlertDescription>{{ error }}</AlertDescription>
            </Alert>

            <Button
              type="submit"
              :disabled="userAuthStore.loading"
              class="h-11 w-full rounded-xl bg-primary font-semibold text-primary-foreground shadow-sm hover:bg-primary-hover"
            >
              <LogIn v-if="!userAuthStore.loading" class="h-4 w-4" />
              {{ userAuthStore.loading ? t('auth.login.submitting') : t('auth.login.submit') }}
            </Button>

            <div v-if="showThirdPartyLogin" class="space-y-4 pt-1">
              <div class="flex items-center gap-3 text-xs text-muted-foreground">
                <span class="h-px flex-1 bg-border/70"></span>
                <span>{{ t('auth.login.socialOr') }}</span>
                <span class="h-px flex-1 bg-border/70"></span>
              </div>
              <div class="space-y-3">
                <Button v-if="showNewAPI" type="button" variant="outline" class="h-11 w-full" :disabled="newAPIPending || userAuthStore.loading" @click="startNewAPI">
                  {{ t('auth.login.newAPI') }}
                </Button>
                <div v-if="showTelegramWidget" class="space-y-2">
                  <div ref="telegramWidgetRef" class="flex justify-center"></div>
                  <p class="text-center text-xs text-muted-foreground">
                    {{ t('auth.login.telegramHint') }}
                  </p>
                </div>
                <div v-else-if="showTelegramOidc" class="space-y-2">
                  <Button type="button" variant="secondary" class="h-11 w-full rounded-xl font-semibold" @click="startTelegramOidc">
                    {{ t('auth.login.telegramOidcButton') }}
                  </Button>
                  <p class="text-center text-xs text-muted-foreground">
                    {{ t('auth.login.telegramOidcHint') }}
                  </p>
                </div>
                <div v-else-if="showMiniAppLoginHint" class="space-y-2">
                  <p class="text-center text-xs text-muted-foreground">
                    {{ attemptingMiniAppLogin ? t('auth.login.telegramMiniAppLoggingIn') : t('auth.login.telegramMiniAppHint') }}
                  </p>
                </div>
                <div v-if="showGoogleLogin" class="space-y-2">
                  <GoogleIdentityButton
                    :client-id="googleClientID"
                    :locale="googleButtonLocale"
                    :ux-mode="googleIdentityUXMode"
                    :login-uri="googleRedirectLoginURI"
                    :prepare-redirect="prepareGoogleRedirectLogin"
                    :disabled="userAuthStore.loading"
                    :loading-label="t('auth.login.googleLoading')"
                    @credential="handleGoogleCredential"
                    @error="handleGoogleScriptError"
                  />
                  <p class="text-center text-xs text-muted-foreground">
                    {{ t('auth.login.googleHint') }}
                  </p>
                </div>
              </div>
            </div>
            <div v-if="showTelegramMiniAppEntry" class="space-y-2 pt-1">
              <p class="text-center text-xs text-muted-foreground">
                {{ t('auth.login.telegramMiniAppEntryHint') }}
              </p>
              <Button type="button" variant="secondary" class="h-11 w-full rounded-xl font-semibold" @click="openTelegramMiniAppEntry">
                {{ t('auth.login.telegramMiniAppEntryAction') }}
              </Button>
            </div>
          </form>

          <div v-if="registrationEnabled" class="mt-6 text-center">
            <router-link
              :to="registerLink"
              class="text-sm font-semibold text-primary underline-offset-4 hover:underline"
            >
              {{ t('auth.login.noAccount') }}
            </router-link>
            <p v-if="inviteOnlyEnabled" class="mt-1.5 text-xs text-muted-foreground">{{ t('auth.login.inviteOnlyHint') }}</p>
          </div>

          <div class="mt-6 flex justify-center border-t border-border/60 pt-5">
            <router-link
              to="/"
              class="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
            >
              <ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" />
              {{ t('auth.login.backHome') }}
            </router-link>
          </div>
        </section>
      </main>
    </div>

    <InviteCodeDialog @success="continueAfterLogin" />
  </div>
</template>

<script setup lang="ts">
import ImageCaptcha from '../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../components/captcha/TurnstileCaptcha.vue'
import FormField from '../../components/FormField.vue'
import GoogleIdentityButton from '../../components/auth/GoogleIdentityButton.vue'
import InviteCodeDialog from '../../components/InviteCodeDialog.vue'
import { useI18n } from 'vue-i18n'
import { Check, ChevronLeft, ShieldCheck, Eye, EyeOff, LogIn } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { useLogin } from '../../composables/useLogin'
import { useAppStore } from '@/stores/app'
import { getImageUrl } from '@/utils/image'
import { computed } from 'vue'

const { t } = useI18n()
const appStore = useAppStore()

const brandSiteName = computed(() => {
  const text = String(appStore.config?.brand?.site_name || '').trim()
  return text !== '' ? text : 'Dujiao-Next'
})
const brandInitial = computed(() => brandSiteName.value.trim().charAt(0).toUpperCase() || 'D')
const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const {
  userAuthStore,
  email, password, showPassword, rememberMe,
  step, totpMode, totpCode, recoveryCode, challengeRemainingSeconds, handleVerify2FA, cancel2FA,
  error, info, formValidation,
  loginCaptchaEnabled, captchaProvider, captchaPayload, turnstileToken, turnstileSiteKey,
  imageCaptchaRef, turnstileRef, handleCaptchaConfigStale,
  registrationEnabled, emailVerificationEnabled, inviteOnlyEnabled, registerLink, continueAfterLogin,
  showTelegramWidget, telegramWidgetRef, showTelegramOidc, startTelegramOidc,
  showNewAPI, newAPIPending, startNewAPI,
  showMiniAppLoginHint, attemptingMiniAppLogin, showTelegramMiniAppEntry, openTelegramMiniAppEntry,
  googleClientID, googleButtonLocale, googleIdentityUXMode, googleRedirectLoginURI,
  prepareGoogleRedirectLogin, showGoogleLogin, showThirdPartyLogin,
  handleGoogleCredential, handleGoogleScriptError,
  handleLogin,
} = useLogin()

// 以下三个引用仅通过模板字符串 ref 绑定（相关逻辑在 composable 内），
// vue-tsc 不将字符串模板 ref 计为使用，这里显式标记避免 noUnusedLocals 误报。
void imageCaptchaRef
void turnstileRef
void telegramWidgetRef
</script>

<style scoped>
:deep(.form-field > label) {
  font-size: 13px;
  font-weight: 500;
  letter-spacing: 0;
  text-transform: none;
}
</style>
