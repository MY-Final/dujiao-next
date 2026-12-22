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
          <article class="theme-float min-w-0 overflow-hidden rounded-[28px] bg-card">
            <div v-if="post.thumbnail" class="px-6 pt-6 md:px-10 md:pt-10">
              <img
                :src="getImageUrl(post.thumbnail)"
                :alt="getLocalizedText(post.title)"
                class="max-h-80 w-full rounded-2xl object-cover"
              />
            </div>

            <header class="px-6 pt-7 md:px-10 md:pt-9" :class="post.thumbnail && 'pt-6 md:pt-7'">
              <div class="flex flex-wrap items-center gap-2.5 text-[13px] text-muted-foreground">
                <Badge variant="secondary">
                  <Bell v-if="post.type === 'notice'" class="h-3 w-3" aria-hidden="true" />
                  <Newspaper v-else class="h-3 w-3" aria-hidden="true" />
                  {{ post.type === 'blog' ? t('nav.blog') : t('nav.notice') }}
                </Badge>
                <time class="tabular-nums">{{ formatDate(post.published_at) }}</time>
              </div>
              <h1 class="post-title mt-4 text-[28px] font-bold tracking-[-0.02em] md:text-[36px]">{{ getLocalizedText(post.title) }}</h1>
              <p v-if="post.summary" class="mt-4 max-w-2xl text-[16px] leading-relaxed text-muted-foreground md:text-[17px]">
                {{ getLocalizedText(post.summary) }}
              </p>
            </header>

            <div class="px-6 md:px-10">
              <div
                v-html="processHtmlForDisplay(getLocalizedText(post.content))"
                class="prose max-w-none theme-prose mt-8 border-t pt-8 dark:prose-invert md:prose-lg"
              ></div>

              <section v-if="relatedProducts?.length" class="mt-10 border-t pt-8">
                <h2 class="text-[17px] font-bold">{{ t('blog.relatedProducts') }}</h2>
                <div class="mt-4 grid grid-cols-1 gap-2 sm:grid-cols-2">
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

            <footer class="mt-10 border-t bg-secondary/40 px-6 py-5 md:px-10">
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
  line-height: 1.2;
  text-wrap: balance;
}
</style>
