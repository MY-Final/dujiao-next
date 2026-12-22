import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useUserAuthStore } from '../stores/userAuth'
import { useUserProfileStore } from '../stores/userProfile'

/** 顶栏展示当前登录用户的头像首字、昵称/邮箱与会员等级 */
export const useNavUser = () => {
  const { t, locale } = useI18n()
  const userAuthStore = useUserAuthStore()
  const userProfileStore = useUserProfileStore()

  const user = computed(() => userAuthStore.user || userProfileStore.profile || {})
  const email = computed(() => String(user.value.email || '').trim())
  const nickname = computed(() => String(user.value.nickname || '').trim())
  const displayName = computed(() => nickname.value || email.value || t('navbar.personalCenter'))
  const initial = computed(() => {
    const chars = Array.from(displayName.value.trim())
    return chars[0]?.toUpperCase() || 'U'
  })
  const levelId = computed(() => Number(user.value.member_level_id || 0))
  const levelName = computed(() => {
    if (!levelId.value) return ''
    const level = userProfileStore.memberLevels.find((item) => Number(item.id) === levelId.value)
    if (!level) return ''
    const loc = String(locale.value)
    return level.name?.[loc] || level.name?.['zh-CN'] || level.name?.['en-US'] || String(level.slug || '')
  })

  watch(
    () => [userAuthStore.isAuthenticated, levelId.value] as const,
    ([authenticated, id]) => {
      if (authenticated && id > 0) void userProfileStore.loadMemberLevels()
    },
    { immediate: true },
  )

  return { email, nickname, displayName, initial, levelName }
}
