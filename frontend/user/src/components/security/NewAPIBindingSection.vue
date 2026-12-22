<template>
  <section class="mb-6 rounded-2xl border p-4">
    <h3 class="text-base font-semibold">{{ t('personalCenter.security.newAPITitle') }}</h3>
    <p v-if="binding" class="mt-1 break-words text-sm text-muted-foreground">
      {{ binding.bound ? t('personalCenter.security.newAPILinked', { user: binding.username }) : t('personalCenter.security.newAPIDescription') }}
    </p>
    <form v-if="binding?.can_manage" class="mt-4 flex flex-wrap items-end gap-3" @submit.prevent="submit">
      <FormField class="min-w-0 flex-1 basis-48" :label="t('personalCenter.security.storePassword')">
        <template #default="{ id }">
          <Input :id="id" v-model="password" type="password" autocomplete="current-password" required />
        </template>
      </FormField>
      <Button type="submit" variant="outline" :disabled="busy || !password">
        {{ binding.bound ? t('personalCenter.security.newAPIUnbind') : t('personalCenter.security.newAPIBind') }}
      </Button>
    </form>
    <p v-else-if="binding" class="mt-2 text-xs text-muted-foreground">{{ t('personalCenter.security.newAPIRequiresPassword') }}</p>
    <p v-if="error" role="alert" class="mt-2 text-sm text-destructive">{{ error }}</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { userAuthAPI } from '@/api'
import FormField from '@/components/FormField.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const emit = defineEmits<{ changed: [message: string] }>()
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const binding = ref<{ bound: boolean; username: string; can_manage: boolean }>()
const password = ref('')
const error = ref('')
const busy = ref(false)

const load = async () => {
  try {
    binding.value = (await userAuthAPI.newAPIBinding()).data.data
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('auth.login.newAPIFailed')
  }
}

onMounted(async () => {
  if (route.query.newapi) {
    const ready = route.query.newapi === 'ready'
    await router.replace({ path: route.path })
    try {
      if (!ready) throw new Error(t('auth.login.newAPIFailed'))
      await userAuthAPI.newAPIBindExchange()
      emit('changed', t('personalCenter.security.newAPIBound'))
    } catch (err) {
      error.value = err instanceof Error ? err.message : t('auth.login.newAPIFailed')
    }
  }
  await load()
})

const submit = async () => {
  if (busy.value || !binding.value?.can_manage) return
  busy.value = true
  error.value = ''
  try {
    if (!binding.value.bound) {
      const { data } = await userAuthAPI.newAPIBindStart(password.value)
      window.location.assign(data.data.auth_url)
      return
    }
    await userAuthAPI.newAPIUnbind(password.value)
    emit('changed', t('personalCenter.security.newAPIUnbound'))
    await load()
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('auth.login.newAPIFailed')
  } finally {
    password.value = ''
    busy.value = false
  }
}
</script>
