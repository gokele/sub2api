// SEERCAT-CUSTOM(model-quality) · Local copy shipped with the lazy admin page.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const zh = {
  view: '切换视图', tasks: '检测任务', schedules: '定时任务', timeline: '分组时间线', groups: '分组', localTime: '本地时间', accounts: '账号时间线', display: '展示管理',
  chooseHour: '选择有作品的时段', now: '回到最新', newer: '较新', older: '较早', emptyHours: '本页近 7 天暂无作品',
  period: '时间线显示方式', day: '按天', hour: '按小时', lastWeek: '近 7 天', today: '今天', yesterday: '昨天',
  weekdays: ['周日', '周一', '周二', '周三', '周四', '周五', '周六'],
  previousWork: '上一张', nextWork: '下一张', emptyTimeline: '暂无展示', noWork: '暂无作品',
  configureRows: '请先在「展示管理」中添加并开启展示行。', removeWork: '从时间线移除', confirmRemove: '确认移除',
  removeNote: '这件作品将从账号时间线和分组时间线中移除，用户也将无法再看到它。检测记录、源码和评级仍按原期限保留。',
  deleteArtwork: '删除作品', confirmDelete: '确认删除', deleted: '已删除', artworkDeleted: '作品已删除',
  deleteNote: '将永久删除这件作品、源码和评级，并从所有时间线移除。检测记录、耗时和用量会保留。此操作无法撤销。',
  recount: '账号或可用性已变化，请重新核对检测对象和请求数。', textOnly: '预览在隔离框中运行上游返回的原始 HTML。以下源码仅以文本显示，可能包含未经验证的脚本。',
  unsupported_platform: '不支持该平台', unsupported_account: '不支持该账号类型', unsupported_model: '不支持该模型',
  unsupported_effort: '不支持该推理强度', disabled: '账号停用或暂停调度', expired: '账号已过期', unavailable_account: '账号暂不可用',
  account_missing: '找不到账号', timeout: '请求超时', invalid_html: '未生成有效的 SVG 网页', probe_unavailable: '检测服务暂不可用',
  timeLimit: '单次检测上限 5 分钟', timeoutNoText: '超时前未收到文本。', timeoutAfterText: '已收到部分文本，超时前未确认响应完成。',
  invalid_upstream: '上游配置异常', missing_credentials: '缺少凭据', proxy_unavailable: '代理不可用', upstream_error: '上游请求失败',
  invalid_response: '上游响应格式异常', incomplete_response: '响应未完整返回', empty_output: '返回内容为空', output_too_large: '返回内容超过大小限制', interrupted: '请求中断',
  title: '鹈鹕骑自行车', prompt: '固定提示词', history: '检测历史', retention: '动画、源码、检测记录和评级保留 7 天，到期自动删除。',
  background: '任务在后台执行，可以放心离开页面，稍后在检测历史中查看。', viewProgress: '查看进度',
  single: '单个账号', group: '指定分组', batch: '批量账号', account: '账号', selectAccount: '搜索并选择账号',
  selectGroup: '搜索并选择分组', add: '继续添加账号', clear: '清空', selected: '已选账号', model: '检测模型',
  custom: '选择或输入模型 ID', effort: '推理强度', inherit: '跟随模型默认', repeats: '每账号次数',
  concurrency: '并发数', estimate: '预计最多请求', firstAccount: '当前首个账号',
  groupRule: '每次只检测组内首个账号 1 次。按账号名称升序排列，同名时 ID 较小的在前。首个账号不符合条件时跳过，不换号。',
  groupUnavailable: '按当前分组状态，本次不会发送请求。', groupLimit: '分组试算超过 1 次，已阻止提交。请检查服务端版本。',
  cost: '消耗上游额度，不扣客户余额。', start: '开始检测', launching: '准备中…',
  limit: '一次最多检测 500 个账号，请缩小选择范围。', confirm: '确认检测', execute: '确认并发送',
  plan: '预计请求', eligible: '可检测账号', skip: '跳过账号', pauseTitle: '暂停账号调度',
  pauseInfo: '暂停后，该账号将不再接收新的调度请求。此操作会影响该账号的所有模型和分组。',
  pause: '暂停调度', paused: '已暂停调度', selectRating: '设置评价',
  excellent: '优秀', normal: '正常', suspect: '疑似降智', unrated: '待评价', failed: '失败', skipped: '已跳过',
  queued: '排队中', running: '检测中', completed: '已完成', cancelled: '已取消', all: '全部',
  results: '检测结果', noResults: '暂无检测结果', emptyHint: '选择账号和模型开始检测，或从历史记录中查看以往的动画。',
  manual: '人工评价仅供参考，不会自动改变账号调度。', unavailable: '当前没有符合条件的账号，请检查模型或更换范围。',
  progress: '进度', cancelJob: '取消检测', cancelInfo: '将停止正在执行和排队的请求，保留已生成的结果。已发出的请求可能仍消耗额度。',
  stop: '确认取消', replay: '重新检测', compare: '并排对比', selectCompare: '加入对比', removeCompare: '移出对比',
  enlarge: '放大', source: '源码', download: '下载 HTML', warning: '原始 HTML 可能包含未经验证的脚本或外链。下载后请在隔离环境中查看。',
  noData: '没有匹配的结果', loading: '正在加载…', error: '加载失败，请重试。', refresh: '刷新',
  actionError: '操作失败，请稍后再试。', retry: '重试', noHistory: '暂无历史记录', previous: '上一页', next: '下一页',
  receivedTokens: '已接收', estimated: '约', estimateHint: '按已收到的文本估算，不计入检测总用量。',
  totalTime: '耗时', firstToken: '首字', inputs: '输入', outputs: '输出', reasoning: '推理', totalUsage: '检测用量',
  svg: 'SVG 元素', animation: '原生动画规则', complete: 'HTML 完整', incomplete: 'HTML 不完整',
  sent: '发往上游', received: '上游返回', noSource: '没有可预览的内容', scope: '检测范围',
  close: '关闭', pinned: '每次检测使用独立对话，固定账号，不自动重试。',
  reconnecting: '正在重新获取进度…', repeatLabel: '轮次', skipReasons: '跳过原因',
  guided: '仅 OpenAI 支持手动指定推理强度。', ratingSaved: '已保存评价',
  previews: '动画预览', skippedHelp: '会跳过不可用或不支持该模型的账号。'
}

const en: typeof zh = {
  view: 'Switch view', tasks: 'Checks', schedules: 'Schedules', timeline: 'Group timeline', groups: 'Groups', localTime: 'Local time', accounts: 'Account timeline', display: 'Display settings',
  chooseHour: 'Select an hour with artwork', now: 'Latest', newer: 'Newer', older: 'Earlier', emptyHours: 'No artwork on this page in the last 7 days',
  period: 'Timeline interval', day: 'Daily', hour: 'Hourly', lastWeek: 'Last 7 days', today: 'Today', yesterday: 'Yesterday',
  weekdays: ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'],
  previousWork: 'Previous animation', nextWork: 'Next animation', emptyTimeline: 'Nothing to display', noWork: 'No animation',
  configureRows: 'Add and enable rows in Display settings first.', removeWork: 'Remove from timeline', confirmRemove: 'Confirm removal',
  removeNote: 'This animation will be hidden from the account and group timelines, including the user view. The original result, source code and rating will keep their existing expiry dates.',
  deleteArtwork: 'Delete artwork', confirmDelete: 'Confirm deletion', deleted: 'Deleted', artworkDeleted: 'Artwork deleted',
  deleteNote: 'This permanently deletes the artwork, its source code and rating, and removes it from all timelines. The run record, duration and usage will remain. This cannot be undone.',
  recount: 'The account or its availability changed. Check the target and request count again.', textOnly: 'Previews run the original HTML in a sandboxed frame. The source below is shown as text and may contain untrusted scripts.',
  unsupported_platform: 'Unsupported platform', unsupported_account: 'Unsupported account type', unsupported_model: 'Unsupported model',
  unsupported_effort: 'Unsupported effort', disabled: 'Account disabled or paused', expired: 'Account expired', unavailable_account: 'Account unavailable',
  account_missing: 'Account not found', timeout: 'Request timed out', invalid_html: 'No valid SVG page was generated', probe_unavailable: 'Service unavailable',
  timeLimit: '5-minute limit per check', timeoutNoText: 'No text arrived before the timeout.', timeoutAfterText: 'Text arrived, but the response did not finish before the timeout.',
  invalid_upstream: 'Upstream misconfigured', missing_credentials: 'Missing credentials', proxy_unavailable: 'Proxy unavailable', upstream_error: 'Upstream request failed',
  invalid_response: 'Invalid upstream response', incomplete_response: 'Incomplete response', empty_output: 'Empty response', output_too_large: 'Output too large', interrupted: 'Request interrupted',
  title: 'Pelican on a bicycle', prompt: 'Fixed prompt', history: 'Run history', retention: 'Animations, source code, runs and ratings are automatically deleted after 7 days.',
  background: 'This check runs in the background. You can leave this page and return to Run history later.', viewProgress: 'View progress',
  single: 'One account', group: 'Group', batch: 'Multiple accounts', account: 'Account', selectAccount: 'Search accounts',
  selectGroup: 'Search groups', add: 'Add another account', clear: 'Clear', selected: 'Selected', model: 'Model',
  custom: 'Select or enter a model ID', effort: 'Reasoning effort', inherit: 'Model default', repeats: 'Runs per account',
  concurrency: 'Concurrency', estimate: 'Maximum requests', firstAccount: 'Current first account',
  groupRule: 'Each run checks the first account in the group once. Accounts are sorted by name, then by ID, both ascending. If the first account is ineligible, the run is skipped without trying another account.',
  groupUnavailable: 'No request will be sent for this group at present.', groupLimit: 'The estimate exceeds one group request. Submission blocked. Check the server version.',
  cost: 'Uses upstream quota. Customer balances are unaffected.', start: 'Start check', launching: 'Preparing…',
  limit: 'Select up to 500 accounts at a time.', confirm: 'Confirm check', execute: 'Confirm and send',
  plan: 'Expected requests', eligible: 'Eligible accounts', skip: 'Skipped accounts', pauseTitle: 'Pause account scheduling',
  pauseInfo: 'This stops new assignments to this account across all models and groups.',
  pause: 'Pause scheduling', paused: 'Scheduling paused', selectRating: 'Set rating',
  excellent: 'Excellent', normal: 'Normal', suspect: 'Suspected decline', unrated: 'Unrated', failed: 'Failed', skipped: 'Skipped',
  queued: 'Queued', running: 'Running', completed: 'Completed', cancelled: 'Cancelled', all: 'All',
  results: 'Results', noResults: 'No results yet', emptyHint: 'Choose an account and model to start, or open a previous run to see its animations.',
  manual: 'Your ratings do not change account scheduling.', unavailable: 'No eligible accounts. Check the model or select a different target.',
  progress: 'Progress', cancelJob: 'Cancel run', cancelInfo: 'Stop active and queued requests and keep completed results. Sent requests may still use quota.',
  stop: 'Cancel run', replay: 'Run again', compare: 'Compare', selectCompare: 'Add to comparison', removeCompare: 'Remove from comparison',
  enlarge: 'Enlarge', source: 'Source', download: 'Download HTML', warning: 'The original HTML may contain untrusted scripts or external links. Open the downloaded file only in an isolated environment.',
  noData: 'No matching results', loading: 'Loading…', error: 'Could not load the data. Please retry.', refresh: 'Refresh',
  actionError: 'Could not complete this action. Please retry.', retry: 'Retry', noHistory: 'No previous runs', previous: 'Previous', next: 'Next',
  receivedTokens: 'Received', estimated: 'Est.', estimateHint: 'Estimated from received text. Excluded from usage totals.',
  totalTime: 'Duration', firstToken: 'First token', inputs: 'Input', outputs: 'Output', reasoning: 'Reasoning', totalUsage: 'Test usage',
  svg: 'SVG elements', animation: 'Native animation rules', complete: 'Complete HTML', incomplete: 'Incomplete HTML',
  sent: 'Sent upstream', received: 'Returned model', noSource: 'Nothing to preview', scope: 'Scope',
  close: 'Close', pinned: 'Each request starts a fresh conversation on the selected account without retries.',
  reconnecting: 'Reconnecting…', repeatLabel: 'Attempt', skipReasons: 'Reasons for skipping',
  guided: 'Custom reasoning effort is only available for OpenAI.', ratingSaved: 'Rating saved',
  previews: 'Animation preview', skippedHelp: 'Unavailable accounts and unsupported models are skipped.'
}

export function useQualityLabels() {
  const { locale } = useI18n({ useScope: 'global' })
  return computed(() => locale.value.startsWith('zh') ? zh : en)
}

export function positiveId(raw: unknown): number | undefined {
  if (typeof raw !== 'number' && (typeof raw !== 'string' || !/^\d+$/.test(raw.trim()))) return
  const value = Number(raw)
  return Number.isSafeInteger(value) && value > 0 ? value : undefined
}

export function qualityReason(labels: typeof zh, reason: string) {
  const key = reason === 'unavailable' ? 'unavailable_account' : reason
  return Object.prototype.hasOwnProperty.call(labels, key) ? labels[key as keyof typeof zh] : key
}
