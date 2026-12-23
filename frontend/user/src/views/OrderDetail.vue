<template>
  <div class="min-h-screen bg-background pt-24 pb-16 text-foreground">
    <div class="container mx-auto max-w-6xl px-4">
      <BreadcrumbNav
        class="mb-5"
        :items="[
          { label: t('nav.home'), to: '/' },
          { label: t('orders.title'), to: '/me/orders' },
          { label: t('orderDetail.title') },
        ]"
      />
      <div class="mb-6">
        <h1 class="mb-1 text-[26px] font-bold tracking-tight md:text-[28px]">{{ t('orderDetail.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('orderDetail.subtitle') }}</p>
      </div>

      <div v-if="loading" class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <div class="space-y-5">
          <div class="theme-float space-y-4 rounded-[22px] bg-card p-5 md:p-6">
            <div class="space-y-2">
              <div class="h-3 w-20 rounded theme-skeleton"></div>
              <div class="h-5 w-56 rounded theme-skeleton"></div>
            </div>
            <div class="grid grid-cols-2 gap-4 border-t pt-4 md:grid-cols-4">
              <div v-for="i in 4" :key="i" class="space-y-2">
                <div class="h-3 w-16 rounded theme-skeleton"></div>
                <div class="h-4 w-24 rounded theme-skeleton"></div>
              </div>
            </div>
          </div>
          <div class="theme-float space-y-4 rounded-[22px] bg-card p-5 md:p-6">
            <div class="h-5 w-28 rounded theme-skeleton"></div>
            <div v-for="i in 2" :key="i" class="flex gap-4">
              <div class="h-14 w-14 shrink-0 rounded-xl theme-skeleton"></div>
              <div class="flex-1 space-y-2">
                <div class="h-4 w-3/4 rounded theme-skeleton"></div>
                <div class="h-3 w-1/2 rounded theme-skeleton"></div>
              </div>
              <div class="h-5 w-20 rounded theme-skeleton"></div>
            </div>
          </div>
        </div>
        <div class="theme-float hidden h-64 rounded-[22px] bg-card p-5 lg:block">
          <div class="h-5 w-24 rounded theme-skeleton"></div>
          <div class="mt-4 space-y-3">
            <div v-for="i in 4" :key="i" class="h-4 w-full rounded theme-skeleton"></div>
          </div>
        </div>
      </div>

      <EmptyState
        v-else-if="!order"
        icon="alert"
        :title="t('orderDetail.notFound')"
        :action-label="t('errorBoundary.retry')"
        @action="debouncedLoadOrder()"
      />

      <div v-else class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <div class="min-w-0 space-y-5">
          <!-- 订单摘要 -->
          <section class="theme-float rounded-[22px] bg-card p-5 md:p-6">
            <div class="flex flex-wrap items-start justify-between gap-4">
              <div class="min-w-0">
                <div class="text-xs text-muted-foreground">{{ t('orders.orderNo') }}</div>
                <div class="mt-1 break-all text-base font-bold tracking-tight text-foreground md:text-lg">{{ order.order_no }}</div>
                <div class="mt-1.5 text-xs text-muted-foreground">
                  {{ t('orderDetail.createdAtLabel') }}：{{ formatDate(order.created_at) }}
                </div>
                <div v-if="order.contact" class="mt-1 text-xs text-muted-foreground">
                  {{ t('orderDetail.contactLabel') }}：{{ order.contact }}
                </div>
              </div>
              <div class="flex flex-col items-start gap-2 sm:items-end">
                <div class="flex flex-wrap items-center gap-2">
                  <Badge :variant="statusVariant(order.status)" size="sm">
                    {{ statusLabel(order.status) }}
                  </Badge>
                  <Button
                    v-if="order.status === 'pending_payment'"
                    as-child
                    size="sm"
                    class="rounded-full bg-foreground font-semibold text-background hover:bg-foreground/85"
                  >
                    <router-link :to="`/pay?order_no=${order.order_no}`">{{ t('orderDetail.payNow') }}</router-link>
                  </Button>
                  <Button
                    v-if="order.status === 'pending_payment'"
                    variant="destructive"
                    size="sm"
                    class="rounded-full"
                    @click="cancelOrder"
                  >
                    {{ t('orderDetail.cancel') }}
                  </Button>
                </div>
                <div class="sm:text-right">
                  <div class="text-xs text-muted-foreground">{{ t('orderDetail.amountTotal') }}</div>
                  <div class="text-xl font-bold text-foreground tabular-nums">{{ formatMoney(order.total_amount, order.currency) }}</div>
                </div>
              </div>
            </div>
          </section>

          <!-- 子订单 -->
          <section v-if="order.children && order.children.length > 0" class="theme-float rounded-[22px] bg-card p-4 md:p-5">
            <div class="mb-3 flex items-center justify-between gap-3 px-1">
              <h2 class="text-[17px] font-bold">{{ t('orderDetail.childOrdersTitle') }}</h2>
              <span class="rounded-full bg-secondary px-2 py-0.5 text-xs font-semibold text-muted-foreground tabular-nums">
                {{ order.children.length }}
              </span>
            </div>

            <div class="space-y-3">
              <article v-for="child in order.children" :key="child.id" class="rounded-2xl border border-border/60 bg-background/40 p-4">
                <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                  <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                      <span class="break-all text-sm font-semibold text-foreground">{{ child.order_no }}</span>
                      <Badge :variant="statusVariant(resolvedChildStatus(child))" size="sm">
                        {{ statusLabel(resolvedChildStatus(child)) }}
                      </Badge>
                    </div>
                    <div class="mt-1 text-xs text-muted-foreground">
                      {{ t('orderDetail.childOrderAmount') }}：{{ formatMoney(child.total_amount, child.currency || order.currency) }}
                    </div>
                  </div>
                  <Button
                    v-if="child.fulfillment?.status === 'delivered' && !isFulfillmentTruncated(child.fulfillment)"
                    size="sm"
                    variant="secondary"
                    class="rounded-full"
                    @click="handleCopyFulfillment(child.fulfillment)"
                  >
                    <Copy v-if="!fulfillmentCopied" class="h-3.5 w-3.5" :stroke-width="2" />
                    <Check v-else class="h-3.5 w-3.5" :stroke-width="2" />
                    {{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}
                  </Button>
                </div>

                <!-- 子订单商品 -->
                <div v-if="child.items && child.items.length" class="mt-3 border-t">
                  <div
                    v-for="(item, cidx) in child.items"
                    :key="cidx"
                    class="flex gap-3 border-b py-3 text-sm last:border-b-0 last:pb-1"
                  >
                    <div class="h-12 w-12 shrink-0 overflow-hidden rounded-xl bg-secondary">
                      <SmartImage
                        :src="orderItemImage(item)"
                        :alt="getLocalizedText(item.title)"
                        img-class="h-full w-full object-cover"
                      />
                    </div>
                    <div class="min-w-0 flex-1">
                      <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
                        <div class="min-w-0 flex-1">
                          <div class="font-medium text-foreground">{{ getLocalizedText(item.title) }}</div>
                          <div class="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
                            <span>{{ t('orderDetail.quantityLabel') }}：{{ item.quantity }}</span>
                            <span v-if="orderItemSkuText(item)">{{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}</span>
                            <span>{{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}</span>
                          </div>
                          <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                            <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="sm" class="rounded-full">{{ tag }}</Badge>
                          </div>
                          <div
                            v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                            class="mt-2 rounded-xl bg-card p-2.5 text-xs text-muted-foreground"
                          >
                            <div class="mb-1 font-semibold">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                            <div v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)" :key="row.key" class="mb-0.5 last:mb-0">
                              <span class="text-foreground">{{ row.label }}</span>：{{ row.value }}
                            </div>
                          </div>
                        </div>
                        <div class="shrink-0 space-y-0.5 text-right text-xs text-muted-foreground tabular-nums">
                          <div>{{ t('orderDetail.unitPriceLabel') }}：{{ formatMoney(item.original_unit_price, order.currency) }}</div>
                          <div>{{ t('orderDetail.totalPriceLabel') }}：{{ formatMoney(item.original_total_price, order.currency) }}</div>
                          <div v-if="hasDiscountAmount(item.coupon_discount_amount)">
                            {{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(item.coupon_discount_amount, order.currency) }}
                          </div>
                          <div v-if="hasDiscountAmount(item.promotion_discount_amount)">
                            {{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(item.promotion_discount_amount, order.currency) }}
                          </div>
                          <div v-if="hasDiscountAmount(item.member_discount_amount)">
                            {{ t('orderDetail.memberDiscountLabel') }}：{{ formatDiscountMoney(item.member_discount_amount, order.currency) }}
                          </div>
                          <div v-if="hasItemDiscount(item)" class="font-medium text-rose-600 dark:text-rose-300">
                            {{ t('orderDetail.itemDiscountTotalLabel') }}：{{ formatItemDiscountTotal(item, order.currency) }}
                          </div>
                          <div class="pt-0.5 text-sm font-semibold text-foreground">
                            {{ t('orderDetail.itemPaidAmountLabel') }}：{{ formatItemPaidAmount(item, order.currency) }}
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div v-else class="mt-3 border-t pt-3 text-sm text-muted-foreground">{{ t('orderDetail.noItems') }}</div>

                <!-- 子订单交付 -->
                <div class="mt-3 border-t pt-3">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                      <span class="text-sm font-semibold text-foreground">{{ t('orderDetail.childFulfillmentTitle') }}</span>
                      <template v-if="child.fulfillment">
                        <span>{{ t('orderDetail.fulfillmentType') }}：{{ fulfillmentTypeLabelText(child.fulfillment.type) }}</span>
                        <span>{{ t('orderDetail.fulfillmentStatus') }}：{{ fulfillmentStatusLabelText(child.fulfillment.status) }}</span>
                      </template>
                    </div>
                    <Button
                      v-if="child.fulfillment && isFulfillmentTruncated(child.fulfillment)"
                      size="sm"
                      :disabled="fulfillmentDownloading"
                      @click="handleDownloadFulfillment(child.order_no || order.order_no)"
                    >
                      <Download class="h-3.5 w-3.5" :stroke-width="2" />
                      {{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}
                    </Button>
                  </div>

                  <template v-if="child.fulfillment">
                    <div v-if="isFulfillmentTruncated(child.fulfillment)" class="mt-2">
                      <div class="mb-2 text-xs text-muted-foreground">{{ t('orderDetail.fulfillmentTotalLines', { count: child.fulfillment.payload_line_count }) }}</div>
                      <div class="mb-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-400">
                        {{ t('orderDetail.fulfillmentTruncatedHint') }}
                      </div>
                      <div class="max-h-48 overflow-y-auto overflow-hidden rounded-xl bg-secondary/60 p-3 text-sm whitespace-pre-wrap break-all text-muted-foreground">{{ child.fulfillment.payload }}</div>
                    </div>
                    <div v-else-if="fulfillmentDeliveryLines(child.fulfillment).length" class="mt-2 space-y-1 overflow-hidden rounded-xl bg-secondary/60 p-3 text-sm break-all text-muted-foreground">
                      <div v-for="(line, index) in fulfillmentDeliveryLines(child.fulfillment)" :key="`child-fulfillment-${child.id}-${index}`">{{ line }}</div>
                    </div>
                    <div v-else-if="child.fulfillment.payload" class="mt-2 overflow-hidden rounded-xl bg-secondary/60 p-3 text-sm whitespace-pre-wrap break-all text-muted-foreground">
                      {{ child.fulfillment.payload }}
                    </div>
                    <div v-if="child.fulfillment.status === 'delivered' && instructionBlocks(child.items).length" class="mt-3 space-y-2">
                      <div v-for="(block, bi) in instructionBlocks(child.items)" :key="`child-inst-${child.id}-${bi}`" class="rounded-xl bg-secondary/60 p-3">
                        <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-foreground">
                          <Info class="h-4 w-4" :stroke-width="2" />
                          {{ t('orderDetail.instructionsTitle') }}
                        </div>
                        <div class="prose prose-sm max-w-none break-words text-muted-foreground dark:prose-invert [&_img]:max-h-80 [&_img]:w-auto" v-html="block.html"></div>
                      </div>
                    </div>
                  </template>
                  <div v-else class="mt-2 text-xs text-muted-foreground">{{ t('orderDetail.childFulfillmentEmpty') }}</div>
                </div>
              </article>
            </div>
          </section>

          <!-- 主订单交付 -->
          <section v-if="order.fulfillment" class="theme-float rounded-[22px] bg-card p-4 md:p-5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                <h2 class="text-[17px] font-bold">{{ t('orderDetail.fulfillmentTitle') }}</h2>
                <span class="text-xs text-muted-foreground">{{ t('orderDetail.fulfillmentType') }}：{{ fulfillmentTypeLabelText(order.fulfillment.type) }}</span>
                <span class="text-xs text-muted-foreground">{{ t('orderDetail.fulfillmentStatus') }}：{{ fulfillmentStatusLabelText(order.fulfillment.status) }}</span>
              </div>
              <div class="flex items-center gap-2">
                <Button
                  v-if="isFulfillmentTruncated(order.fulfillment)"
                  size="sm"
                  :disabled="fulfillmentDownloading"
                  @click="handleDownloadFulfillment(order.order_no)"
                >
                  <Download class="h-3.5 w-3.5" :stroke-width="2" />
                  {{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}
                </Button>
                <Button
                  v-if="order.fulfillment.status === 'delivered' && !isFulfillmentTruncated(order.fulfillment)"
                  size="sm"
                  variant="secondary"
                  class="rounded-full"
                  @click="handleCopyFulfillment(order.fulfillment)"
                >
                  <Copy v-if="!fulfillmentCopied" class="h-3.5 w-3.5" :stroke-width="2" />
                  <Check v-else class="h-3.5 w-3.5" :stroke-width="2" />
                  {{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}
                </Button>
              </div>
            </div>
            <div v-if="isFulfillmentTruncated(order.fulfillment)" class="mt-3">
              <div class="mb-2 text-xs text-muted-foreground">{{ t('orderDetail.fulfillmentTotalLines', { count: order.fulfillment.payload_line_count }) }}</div>
              <div class="mb-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-400">
                {{ t('orderDetail.fulfillmentTruncatedHint') }}
              </div>
              <div class="max-h-64 overflow-y-auto overflow-hidden rounded-xl bg-secondary/60 p-3 text-sm whitespace-pre-wrap break-all text-muted-foreground">{{ order.fulfillment.payload }}</div>
            </div>
            <div v-else-if="fulfillmentDeliveryLines(order.fulfillment).length" class="mt-3 space-y-1 overflow-hidden rounded-xl bg-secondary/60 p-3 text-sm break-all text-muted-foreground">
              <div v-for="(line, index) in fulfillmentDeliveryLines(order.fulfillment)" :key="`fulfillment-${order.order_no || 'order'}-${index}`">{{ line }}</div>
            </div>
            <div v-else class="mt-3 overflow-hidden rounded-xl bg-secondary/60 p-3 text-sm whitespace-pre-wrap break-all text-muted-foreground">
              {{ order.fulfillment.payload }}
            </div>
            <div v-if="order.fulfillment.status === 'delivered' && instructionBlocks(order.items).length" class="mt-3 space-y-2">
              <div v-for="(block, bi) in instructionBlocks(order.items)" :key="`order-inst-${bi}`" class="rounded-xl bg-secondary/60 p-3">
                <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-foreground">
                  <Info class="h-4 w-4" :stroke-width="2" />
                  {{ t('orderDetail.instructionsTitle') }}
                </div>
                <div class="prose prose-sm max-w-none break-words text-muted-foreground dark:prose-invert [&_img]:max-h-80 [&_img]:w-auto" v-html="block.html"></div>
              </div>
            </div>
          </section>

          <!-- 无子订单时展示主订单商品明细 -->
          <section v-if="!(order.children && order.children.length)" class="theme-float rounded-[22px] bg-card p-4 md:p-5">
            <h2 class="mb-1 px-1 text-[17px] font-bold">{{ t('orderDetail.itemsTitle') }}</h2>
            <div v-if="order.items && order.items.length > 0" class="divide-y">
              <div v-for="(item, idx) in order.items" :key="idx" class="flex gap-3 py-3">
                <div class="h-12 w-12 shrink-0 overflow-hidden rounded-xl bg-secondary">
                  <SmartImage
                    :src="orderItemImage(item)"
                    :alt="getLocalizedText(item.title)"
                    img-class="h-full w-full object-cover"
                  />
                </div>
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
                    <div class="min-w-0 flex-1">
                      <div class="text-sm font-medium text-foreground">{{ getLocalizedText(item.title) }}</div>
                      <div class="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
                        <span>{{ t('orderDetail.quantityLabel') }}：{{ item.quantity }}</span>
                        <span v-if="orderItemSkuText(item)">{{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}</span>
                        <span>{{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}</span>
                      </div>
                      <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                        <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="sm" class="rounded-full">{{ tag }}</Badge>
                      </div>
                      <div
                        v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                        class="mt-2 rounded-xl bg-card p-2.5 text-xs text-muted-foreground"
                      >
                        <div class="mb-1 font-semibold">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                        <div v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)" :key="row.key" class="mb-0.5 last:mb-0">
                          <span class="text-foreground">{{ row.label }}</span>：{{ row.value }}
                        </div>
                      </div>
                    </div>
                    <div class="shrink-0 space-y-0.5 text-right text-xs text-muted-foreground tabular-nums">
                      <div>{{ t('orderDetail.unitPriceLabel') }}：{{ formatMoney(item.original_unit_price, order.currency) }}</div>
                      <div>{{ t('orderDetail.totalPriceLabel') }}：{{ formatMoney(item.original_total_price, order.currency) }}</div>
                      <div v-if="hasDiscountAmount(item.coupon_discount_amount)">
                        {{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(item.coupon_discount_amount, order.currency) }}
                      </div>
                      <div v-if="hasDiscountAmount(item.promotion_discount_amount)">
                        {{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(item.promotion_discount_amount, order.currency) }}
                      </div>
                      <div v-if="hasDiscountAmount(item.wholesale_discount_amount)">
                        {{ t('orderDetail.wholesaleDiscountLabel') }}：{{ formatDiscountMoney(item.wholesale_discount_amount, order.currency) }}
                      </div>
                      <div v-if="hasDiscountAmount(item.member_discount_amount)">
                        {{ t('orderDetail.memberDiscountLabel') }}：{{ formatDiscountMoney(item.member_discount_amount, order.currency) }}
                      </div>
                      <div v-if="hasItemDiscount(item)" class="font-medium text-rose-600 dark:text-rose-300">
                        {{ t('orderDetail.itemDiscountTotalLabel') }}：{{ formatItemDiscountTotal(item, order.currency) }}
                      </div>
                      <div class="pt-0.5 text-sm font-semibold text-foreground">
                        {{ t('orderDetail.itemPaidAmountLabel') }}：{{ formatItemPaidAmount(item, order.currency) }}
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else class="py-2 text-sm text-muted-foreground">{{ t('orderDetail.noItems') }}</div>
          </section>
        </div>

        <!-- 右侧汇总 -->
        <aside class="space-y-4 lg:sticky lg:top-24">
          <section class="theme-float rounded-[22px] bg-card p-5">
            <h2 class="text-[15px] font-bold">{{ t('orderDetail.amountTitle') }}</h2>
            <div class="mt-3 space-y-2 text-sm">
              <div class="flex items-center justify-between gap-3">
                <span class="text-muted-foreground">{{ t('orderDetail.amountOriginal') }}</span>
                <span class="tabular-nums text-foreground">{{ formatMoney(order.original_amount, order.currency) }}</span>
              </div>
              <div class="flex items-center justify-between gap-3">
                <span class="text-muted-foreground">{{ t('orderDetail.amountDiscount') }}</span>
                <span class="tabular-nums" :class="hasDiscountAmount(order.discount_amount) ? 'text-rose-600 dark:text-rose-300' : 'text-foreground'">
                  {{ formatDiscountMoney(order.discount_amount, order.currency) }}
                </span>
              </div>
              <div v-if="hasAmount(order.wallet_paid_amount)" class="flex items-center justify-between gap-3">
                <span class="text-muted-foreground">{{ t('orderDetail.amountWalletPaid') }}</span>
                <span class="tabular-nums text-foreground">{{ formatMoney(order.wallet_paid_amount, order.currency) }}</span>
              </div>
              <div v-if="hasAmount(order.online_paid_amount)" class="flex items-center justify-between gap-3">
                <span class="text-muted-foreground">{{ t('orderDetail.amountOnlinePaid') }}</span>
                <span class="tabular-nums text-foreground">{{ formatMoney(order.online_paid_amount, order.currency) }}</span>
              </div>
              <div v-if="hasAmount(order.refunded_amount)" class="flex items-center justify-between gap-3">
                <span class="text-muted-foreground">{{ t('orderDetail.amountRefunded') }}</span>
                <span class="tabular-nums text-foreground">{{ formatMoney(order.refunded_amount, order.currency) }}</span>
              </div>
              <div v-if="hasDiscountAmount(order.member_discount_amount)" class="flex items-center justify-between gap-3">
                <span class="text-amber-700 dark:text-amber-400">{{ t('orderDetail.amountMemberDiscount') }}</span>
                <span class="tabular-nums text-amber-700 dark:text-amber-400">{{ formatDiscountMoney(order.member_discount_amount, order.currency) }}</span>
              </div>
              <div v-if="hasDiscountAmount(order.wholesale_discount_amount)" class="flex items-center justify-between gap-3">
                <span class="text-emerald-700 dark:text-emerald-400">{{ t('orderDetail.amountWholesaleDiscount') }}</span>
                <span class="tabular-nums text-emerald-700 dark:text-emerald-400">{{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}</span>
              </div>
              <div class="flex items-center justify-between gap-3 border-t pt-3 text-base font-bold">
                <span>{{ t('orderDetail.amountTotal') }}</span>
                <span class="tabular-nums">{{ formatMoney(order.total_amount, order.currency) }}</span>
              </div>
            </div>
          </section>

          <section v-if="showTimeCard" class="theme-float rounded-[22px] bg-card p-5">
            <h2 class="text-[15px] font-bold">{{ t('orderDetail.timeTitle') }}</h2>
            <dl class="mt-3 space-y-2 text-sm">
              <div class="flex items-center justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('orderDetail.createdAtLabel') }}</dt>
                <dd class="text-foreground">{{ formatDate(order.created_at) }}</dd>
              </div>
              <div v-if="order.paid_at" class="flex items-center justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('orderDetail.paidAtLabel') }}</dt>
                <dd class="text-foreground">{{ formatDate(order.paid_at) }}</dd>
              </div>
              <div v-if="order.expires_at" class="flex items-center justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('orderDetail.expiresAtLabel') }}</dt>
                <dd class="text-foreground">{{ formatDate(order.expires_at) }}</dd>
              </div>
              <div v-if="order.canceled_at" class="flex items-center justify-between gap-3">
                <dt class="text-muted-foreground">{{ t('orderDetail.canceledAtLabel') }}</dt>
                <dd class="text-foreground">{{ formatDate(order.canceled_at) }}</dd>
              </div>
            </dl>
          </section>

          <section v-if="showRefundRecordsCard" class="theme-float rounded-[22px] bg-card p-5">
            <h2 class="text-[15px] font-bold">{{ t('orderDetail.refundRecordsTitle') }}</h2>
            <div v-if="refundRecords.length > 0" class="mt-3 space-y-2">
              <div
                v-for="(record, idx) in refundRecords"
                :key="`refund-record-row-${idx}`"
                class="rounded-xl bg-secondary/60 p-3 text-xs"
              >
                <div class="flex items-center justify-between gap-2">
                  <span class="text-muted-foreground">{{ formatDate(record.created_at) }}</span>
                  <span class="font-semibold text-foreground tabular-nums">{{ formatMoney(record.amount, record.currency || order.currency) }}</span>
                </div>
                <p class="mt-1 whitespace-pre-wrap break-words text-muted-foreground">{{ refundReasonText(record.remark) }}</p>
              </div>
            </div>
            <p v-else class="mt-2 text-sm text-muted-foreground">{{ t('orderDetail.refundRecordsEmpty') }}</p>
          </section>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Copy, Check, Download, Info } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import EmptyState from '../components/EmptyState.vue'
import BreadcrumbNav from '../components/BreadcrumbNav.vue'
import SmartImage from '../components/SmartImage.vue'
import { useOrderDetail } from '../composables/useOrderDetail'

const { t } = useI18n()

const {
  loading, order, debouncedLoadOrder, cancelOrder,
  statusLabel, statusVariant, fulfillmentTypeLabelText, fulfillmentStatusLabelText,
  formatDate, getLocalizedText, formatMoney, formatDiscountMoney, hasDiscountAmount, hasAmount,
  refundReasonText, showRefundRecordsCard, refundRecords, showTimeCard,
  orderItemImage, orderItemSkuText, manualSubmissionRows,
  hasItemDiscount, formatItemDiscountTotal, formatItemPaidAmount, resolvedChildStatus,
  fulfillmentDeliveryLines, instructionBlocks, isFulfillmentTruncated,
  fulfillmentCopied, handleCopyFulfillment, fulfillmentDownloading, handleDownloadFulfillment,
} = useOrderDetail()
</script>
