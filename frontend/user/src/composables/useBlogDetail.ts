import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { postAPI } from '../api'
import { debounceAsync } from '../utils/debounce'
import { useLocalized } from './useProduct'
import { usePageSeo } from './usePageSeo'
import { setActivePostType } from './useNavConfig'
import { resolvePostType } from '../utils/navActive'

/**
 * 文章/公告详情共享逻辑（classic + vault 双模板共用）。
 * 完整保留原 views/BlogDetail.vue 的行为，仅抽离为 composable。
 */
export function useBlogDetail() {
  const route = useRoute()
  const { t } = useI18n()
  const appStore = useAppStore()
  const { formatPrice } = useLocalized()

  const loading = ref(true)
  const post = ref<any>(null)
  const relatedProducts = computed<any[]>(() =>
    Array.isArray(post.value?.related_products) ? post.value.related_products : [],
  )
  const recentPosts = ref<any[]>([])
  const recentLoading = ref(false)

  const getLocalizedText = (jsonData: any) => {
    if (!jsonData) return ''
    const locale = appStore.locale
    return jsonData[locale] || jsonData['zh-CN'] || jsonData['en-US'] || ''
  }

  const formatDate = (dateString: string) => {
    if (!dateString) return ''
    const date = new Date(dateString)
    return date.toLocaleDateString(appStore.locale, {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    })
  }

  usePageSeo({
    title: () => post.value ? getLocalizedText(post.value.title) : '',
    description: () => post.value ? getLocalizedText(post.value.summary) : '',
    image: () => post.value?.thumbnail || '',
    canonicalPath: () => `/blog/${(route.params.slug as string) || ''}`,
    type: () => 'article',
  })

  const backLink = computed(() => {
    if (!post.value) return '/blog'
    return post.value.type === 'notice' ? '/notice' : '/blog'
  })

  const backText = computed(() => {
    if (!post.value) return t('blogDetail.backToBlog')
    return post.value.type === 'notice' ? t('blogDetail.backToNotice') : t('blogDetail.backToBlog')
  })

  let requestId = 0

  const loadRecentPosts = async (type: 'blog' | 'notice', currentSlug: string, request: number) => {
    recentLoading.value = true
    try {
      const response = await postAPI.list({ type, page: 1, page_size: 6 })
      if (request !== requestId) return
      const items = Array.isArray(response.data?.data) ? response.data.data : []
      recentPosts.value = items
        .filter((item: any) => item.slug !== currentSlug)
        .slice(0, 5)
    } catch (error) {
      if (request !== requestId) return
      console.error('Failed to load recent posts:', error)
      recentPosts.value = []
    } finally {
      if (request === requestId) recentLoading.value = false
    }
  }

  const loadPost = async () => {
    const currentRequest = ++requestId
    loading.value = true
    recentPosts.value = []
    recentLoading.value = false
    setActivePostType(null)
    try {
      const slug = route.params.slug as string
      const response = await postAPI.detail(slug)
      if (currentRequest !== requestId) return
      post.value = response.data.data || null
      const type = resolvePostType(post.value?.type)
      setActivePostType(type)
      if (type) void loadRecentPosts(type, slug, currentRequest)
    } catch (error) {
      if (currentRequest !== requestId) return
      console.error('Failed to load post:', error)
      post.value = null
      setActivePostType(null)
    } finally {
      if (currentRequest === requestId) loading.value = false
    }
  }

  const debouncedLoadPost = debounceAsync(loadPost, 300)

  watch(() => route.params.slug, (slug) => {
    if (route.name === 'blog-detail' && slug) loadPost()
  })

  onMounted(() => {
    loadPost()
  })

  onUnmounted(() => {
    requestId++
    setActivePostType(null)
    recentPosts.value = []
    recentLoading.value = false
    debouncedLoadPost.cancel()
  })

  return {
    loading,
    post,
    relatedProducts,
    recentPosts,
    recentLoading,
    getLocalizedText,
    formatDate,
    formatPrice,
    backLink,
    backText,
  }
}
