<template>
  <div class="min-h-screen bg-background pb-20 pt-24 text-foreground">
    <div class="container mx-auto max-w-6xl px-4">
      <div v-if="loading" class="space-y-5">
        <div class="theme-skeleton h-5 w-1/3 rounded"></div>
        <div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
          <div class="theme-skeleton h-[520px] rounded-[28px]"></div>
          <div class="theme-skeleton hidden h-72 rounded-[24px] lg:block"></div>
        </div>
      </div>

      <template v-else-if="post">
        <nav class="mb-5 flex min-w-0 items-center gap-2 text-sm text-muted-foreground" :aria-label="t('breadcrumb.label')">
          <router-link to="/" class="shrink-0 transition-colors hover:text-foreground">{{ t('nav.home') }}</router-link>
          <span aria-hidden="true">/</span>
          <router-link :to="backLink" class="shrink-0 transition-colors hover:text-foreground">
            {{ post.type === 'blog' ? t('nav.blog') : t('nav.notice') }}
          </router-link>
          <span aria-hidden="true">/</span>
          <span class="min-w-0 truncate text-foreground">{{ getLocalizedText(post.title) }}</span>
        </nav>

        <div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
          <article class="theme-float min-w-0 overflow-hidden rounded-[24px] bg-card md:rounded-[28px]">
            <div v-if="post.thumbnail" class="px-5 pt-5 md:px-8 md:pt-8">
              <img
                :src="getImageUrl(post.thumbnail)"
                :alt="getLocalizedText(post.title)"
                class="max-h-72 w-full rounded-2xl object-cover"
              />
            </div>

            <header class="px-5 pt-5 md:px-8 md:pt-7" :class="post.thumbnail && 'pt-5 md:pt-6'">
              <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                <Badge variant="secondary" class="px-2 py-0.5 text-[11px]">
                  <Bell v-if="post.type === 'notice'" class="h-3 w-3" aria-hidden="true" />
                  <Newspaper v-else class="h-3 w-3" aria-hidden="true" />
                  {{ post.type === 'blog' ? t('nav.blog') : t('nav.notice') }}
                </Badge>
                <time class="tabular-nums">{{ formatDate(post.published_at) }}</time>
              </div>
              <h1 class="post-title mt-3 text-[22px] font-bold tracking-[-0.02em] md:text-[26px]">{{ getLocalizedText(post.title) }}</h1>
              <p v-if="post.summary" class="mt-2.5 max-w-2xl text-[13.5px] leading-relaxed text-muted-foreground">
                {{ getLocalizedText(post.summary) }}
              </p>
            </header>

            <div class="px-5 md:px-8">
              <div
                v-html="processHtmlForDisplay(getLocalizedText(post.content))"
                class="article-rich-content theme-prose mt-5 max-w-none border-t pt-5"
              ></div>

              <section v-if="relatedProducts?.length" class="mt-7 border-t pt-6">
                <h2 class="text-[15px] font-bold">{{ t('blog.relatedProducts') }}</h2>
                <div class="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
                  <router-link
                    v-for="rp in relatedProducts"
                    :key="rp.id"
                    :to="`/products/${rp.slug}`"
                    class="flex items-center gap-3 rounded-2xl bg-secondary/60 p-2 pr-4 transition-colors hover:bg-secondary focus-visible:outline-2 focus-visible:outline-primary"
                  >
                    <div v-if="rp.image" class="h-14 w-14 shrink-0 overflow-hidden rounded-xl bg-card">
                      <img :src="getImageUrl(rp.image)" alt="" loading="lazy" class="h-full w-full object-cover" />
                    </div>
                    <div class="min-w-0 flex-1" :class="!rp.image && 'pl-2'">
                      <div class="truncate text-[15px] font-semibold">{{ getLocalizedText(rp.title) }}</div>
                      <div class="mt-0.5 text-sm font-bold tabular-nums">{{ formatPrice(rp.price_amount) }}</div>
                    </div>
                    <ChevronRight class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                  </router-link>
                </div>
              </section>
            </div>

            <footer class="mt-7 border-t bg-secondary/40 px-5 py-4 md:px-8">
              <router-link :to="backLink" class="theme-pill-link pl-2.5 pr-3.5">
                <ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" />{{ backText }}
              </router-link>
            </footer>
          </article>

          <aside class="lg:sticky lg:top-24">
            <div class="theme-float rounded-[24px] bg-card p-4 md:p-5">
              <div class="flex items-center justify-between gap-3 px-1">
                <h2 class="text-[15px] font-bold">{{ t('home.latest.title') }}</h2>
                <router-link :to="backLink" class="theme-pill-link">
                  {{ post.type === 'blog' ? t('nav.blog') : t('nav.notice') }}
                  <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
                </router-link>
              </div>

              <div v-if="recentLoading" class="mt-3 space-y-1">
                <div v-for="i in 3" :key="i" class="space-y-2 px-1 py-3">
                  <div class="theme-skeleton h-4 w-5/6 rounded"></div>
                  <div class="theme-skeleton h-3 w-1/3 rounded"></div>
                </div>
              </div>

              <ol v-else-if="recentPosts?.length" class="mt-3 divide-y">
                <li v-for="item in recentPosts" :key="item.id">
                  <router-link
                    :to="`/blog/${item.slug}`"
                    class="group flex items-start gap-3 px-1 py-3 transition-colors focus-visible:outline-2 focus-visible:outline-primary"
                  >
                    <div v-if="item.thumbnail" class="h-12 w-12 shrink-0 overflow-hidden rounded-xl bg-secondary">
                      <img :src="getImageUrl(item.thumbnail)" alt="" loading="lazy" class="h-full w-full object-cover" />
                    </div>
                    <div class="min-w-0 flex-1">
                      <h3 class="line-clamp-2 text-[13.5px] font-semibold leading-snug transition-colors group-hover:text-primary">
                        {{ getLocalizedText(item.title) }}
                      </h3>
                      <time class="mt-1 block text-xs tabular-nums text-muted-foreground">{{ formatDate(item.published_at) }}</time>
                    </div>
                  </router-link>
                </li>
              </ol>
            </div>
          </aside>
        </div>
      </template>

      <div v-else class="theme-float mx-auto max-w-xl rounded-[28px] bg-card px-6 py-20 text-center">
        <AlertCircle class="mx-auto mb-5 h-14 w-14 text-muted-foreground" :stroke-width="1.5" />
        <p class="mb-6 text-lg text-muted-foreground">{{ t('blogDetail.notFound') }}</p>
        <Button as-child class="h-11 rounded-full bg-foreground px-6 font-semibold text-background hover:bg-foreground/85">
          <router-link to="/blog">{{ t('blogDetail.backToBlog') }}</router-link>
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { AlertCircle, Bell, ChevronLeft, ChevronRight, Newspaper } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { processHtmlForDisplay } from '../utils/content'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useBlogDetail } from '../composables/useBlogDetail'

const { t } = useI18n()

const {
  loading, post, relatedProducts, recentPosts, recentLoading, getLocalizedText, formatDate, formatPrice, backLink, backText,
} = useBlogDetail()
</script>

<style scoped>
.post-title {
  line-height: 1.35;
  text-wrap: balance;
}

.article-rich-content {
  font-size: 13.5px;
  line-height: 1.75;
  color: var(--ui-text-secondary);
  overflow-wrap: anywhere;
}

.article-rich-content :deep(h1),
.article-rich-content :deep(h2) {
  margin: 1.1em 0 0.45em;
  font-size: 16.5px;
  font-weight: 700;
  line-height: 1.45;
  color: var(--ui-text-primary);
}

.article-rich-content :deep(h1:first-child),
.article-rich-content :deep(h2:first-child) {
  margin-top: 0;
}

.article-rich-content :deep(h3),
.article-rich-content :deep(h4) {
  margin: 0.95em 0 0.4em;
  font-size: 14.5px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--ui-text-primary);
}

.article-rich-content :deep(p) {
  margin: 0.5em 0;
}

.article-rich-content :deep(ul),
.article-rich-content :deep(ol) {
  margin: 0.55em 0;
  padding-left: 1.25em;
}

.article-rich-content :deep(li) {
  margin: 0.3em 0;
}

.article-rich-content :deep(li::marker) {
  color: var(--ui-text-muted);
}

.article-rich-content :deep(strong) {
  font-weight: 600;
  color: var(--ui-text-primary);
}

.article-rich-content :deep(a) {
  word-break: break-word;
}

.article-rich-content :deep(blockquote) {
  margin: 0.75em 0;
  padding: 0.65em 0.9em;
}

.article-rich-content :deep(img) {
  margin: 0.75em 0;
  border-radius: 12px;
}

.article-rich-content :deep(table) {
  font-size: 12.5px;
}
</style>
