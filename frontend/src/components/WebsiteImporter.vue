<script setup>
import { computed, onMounted, ref } from 'vue'
import { ApplyBuildPreview, CheckForUpdate, CurrentVersion, FindDefaultSavePath, InstallUpdate, PreviewBuildURL, ConvertBuildURL } from '../../wailsjs/go/main/BuildURLImportService'

const savePath = ref('')
const buildURL = ref('')
const targetUnitID = ref('')
const preview = ref(null)
const portableJSON = ref('')
const busy = ref(false)
const status = ref('')
const error = ref('')
const version = ref('')
const update = ref(null)
const updateBusy = ref(false)

const slots = computed(() => preview.value?.context?.slots || [])
const selectedSlot = computed(() => slots.value.find(item => Number(item.unitId) === Number(targetUnitID.value)))
const missing = computed(() => preview.value?.draft?.missing || [])
const canWrite = computed(() => !!preview.value && !missing.value.length && !!targetUnitID.value)

function clearMessage() { status.value = ''; error.value = '' }
function setError(value) { status.value = ''; error.value = String(value || '操作失败') }
function formatTrait(item) {
  const primary = `${item.primaryTraitName || item.primaryTraitHash || '—'} Lv.${item.primaryTraitLevel || 0}`
  const secondary = item.secondaryTraitHash ? ` · ${item.secondaryTraitName || item.secondaryTraitHash} Lv.${item.secondaryTraitLevel || 0}` : ''
  return `${item.name || item.hash} Lv.${item.level}${primary ? ` · ${primary}` : ''}${secondary}`
}
function formatOverlimit(item) {
  if (!item?.attributeHash) return '空槽'
  return `${item.name || item.attributeHash} Lv.${item.level} +${item.value || 0}`
}
function chooseFirstEmpty() {
  const empty = slots.value.find(item => !item.occupied)
  targetUnitID.value = String(empty?.unitId || slots.value[0]?.unitId || '')
}
async function parseBuild() {
  clearMessage()
  if (!buildURL.value.trim()) return setError('请粘贴 relink.cleista.cc 配装链接')
  busy.value = true
  preview.value = null
  portableJSON.value = ''
  try {
    const converted = JSON.parse(await ConvertBuildURL(buildURL.value.trim()))
    preview.value = {
      character: { charaName: converted.character?.name, charaHash: '', loadouts: [] },
      share: converted.share,
      shareJson: converted.shareJson,
      context: null,
      draft: null,
      masteryWarning: converted.masterySynced
        ? `已同步 ${converted.masterySynced} 个可选专精节点。网站的 ${converted.masteryIgnored || 0} 个根节点或 100 点专精卡由游戏自动计算。`
        : '该配装没有可写入的专精节点。'
    }
    portableJSON.value = converted.shareJson || JSON.stringify(converted.share || {}, null, 2)
    if (savePath.value.trim()) {
      try {
        const resolved = JSON.parse(await PreviewBuildURL(savePath.value.trim(), buildURL.value.trim()))
        preview.value = resolved
        portableJSON.value = resolved.shareJson || portableJSON.value
        chooseFirstEmpty()
        status.value = `已解析 ${resolved.character?.charaName || resolved.share?.charaName || '角色'}，可以预览并导入`
      } catch (resolveErr) {
        const message = String(resolveErr || '')
        if (message.includes('没有任何已保存的配装')) {
          status.value = 'JSON 已生成。该角色在存档中没有种子配装，暂时不能安全定位写入块。请先在游戏里保存一套该角色配装，再重新解析。'
        } else {
          status.value = `JSON 已生成，但未完成存档预览：${message}`
        }
      }
    } else {
      status.value = 'JSON 已生成，可直接复制。填写存档路径后可继续预览和导入。'
    }
  } catch (err) { setError(err) } finally { busy.value = false }
}
async function writeBuild(copy) {
  clearMessage()
  if (!canWrite.value) return setError(missing.value.length ? `有项目无法解析：${missing.value.join('、')}` : '请先解析配装并选择槽位')
  if (!copy && !confirm('将直接覆盖原存档。请确认游戏已退出并且已有备份。继续吗？')) return
  busy.value = true
  try {
    const output = copy ? `${savePath.value.trim()}.build-import.dat` : ''
    const result = JSON.parse(await ApplyBuildPreview(savePath.value.trim(), JSON.stringify(preview.value), output, Number(targetUnitID.value)))
    status.value = `写入完成，创建因子 ${result.createdCount || 0} 个，输出 ${result.outputPath || savePath.value.trim()}`
  } catch (err) { setError(err) } finally { busy.value = false }
}
async function copyJSON() {
  if (!portableJSON.value) return setError('请先解析配装链接')
  try { await navigator.clipboard.writeText(portableJSON.value); status.value = 'JSON 已复制，可粘贴到 兼容的 GBFR 配装导入功能' } catch (err) { setError(err) }
}
function downloadJSON() {
  if (!portableJSON.value) return setError('请先解析配装链接')
  const blobURL = URL.createObjectURL(new Blob([portableJSON.value], { type: 'application/json;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = blobURL
  link.download = 'gbfr-loadout.json'
  link.click()
  URL.revokeObjectURL(blobURL)
  status.value = 'JSON 文件已下载'
}
async function checkUpdate() {
  updateBusy.value = true
  try { update.value = JSON.parse(await CheckForUpdate()); status.value = update.value.hasUpdate ? `发现新版本 ${update.value.latestVersion}` : '当前已是最新版本' } catch (err) { setError(err) } finally { updateBusy.value = false }
}
async function installUpdate() {
  const asset = (update.value?.assets || []).find(item => /\.exe$/i.test(item.name || ''))
  if (!asset?.url) return setError('没有可用的 Windows 更新文件')
  if (!confirm(`下载 ${update.value.latestVersion} 并重启工具？`)) return
  updateBusy.value = true
  try { await InstallUpdate(asset.url); status.value = '更新已下载，工具即将重启' } catch (err) { setError(err); updateBusy.value = false }
}
onMounted(async () => {
  try { savePath.value = await FindDefaultSavePath(); version.value = await CurrentVersion() } catch (err) { setError(err) }
})
</script>

<template>
  <main class="app-shell">
    <header class="hero">
      <div>
        <p class="eyebrow">GRANBLUE FANTASY: RELINK</p>
        <h1>GBFR Loadout Importer</h1>
        <p class="subtitle">粘贴配装链接，生成可复制的 JSON，也可以直接写入存档。</p>
      </div>
      <div class="update-box">
        <span>当前版本 {{ version || '—' }}</span>
        <button class="ghost" :disabled="updateBusy" @click="checkUpdate">{{ updateBusy ? '检查中…' : '检查更新' }}</button>
        <button v-if="update?.hasUpdate" class="update-button" :disabled="updateBusy" @click="installUpdate">更新到 {{ update.latestVersion }}</button>
      </div>
    </header>

    <section class="panel input-panel">
      <div class="panel-title"><span>1</span><div><h2>粘贴链接</h2><p>先转 JSON，填入存档路径后可继续直接导入</p></div></div>
      <label>存档路径<input v-model="savePath" placeholder="C:\\Users\\用户名\\AppData\\Local\\GBFR\\Saved\\SaveGames\\SaveData1.dat" /></label>
      <label>配装链接<input v-model="buildURL" placeholder="https://relink.cleista.cc/zh-CN/build/charlotta/9810-2" @keyup.enter="parseBuild" /></label>
      <button class="primary" :disabled="busy" @click="parseBuild">{{ busy ? '处理中…' : '转 JSON 并预览' }}</button>
    </section>

    <section v-if="preview" class="panel preview-panel">
      <div class="panel-title"><span>2</span><div><h2>预览配装</h2><p>{{ preview.character?.charaName }} · {{ preview.share?.name || '未命名配装' }}</p></div></div>
      <div v-if="preview.masteryWarning" class="warning">{{ preview.masteryWarning }}</div>
      <div v-if="missing.length" class="warning">无法解析的项目：{{ missing.join('、') }}</div>
      <div class="summary-row">
        <div><small>角色</small><strong>{{ preview.character?.charaName }}</strong></div>
        <div><small>武器</small><strong>{{ preview.share?.weaponName || preview.share?.weaponHash }}</strong></div>
        <div><small>因子</small><strong>{{ preview.share?.sigils?.length || 0 }} 个</strong></div>
        <div><small>技能</small><strong>{{ preview.share?.skills?.length || 0 }} 个</strong></div>
        <div><small>专精</small><strong>{{ preview.share?.masteryHashes?.length || 0 }} 个</strong></div>
      </div>
      <label>导入目标槽位<select v-model="targetUnitID"><option v-for="slot in slots" :key="slot.unitId" :value="String(slot.unitId)">{{ slot.name || '空槽' }} · UnitID {{ slot.unitId }}{{ slot.occupied ? ' · 已占用' : '' }}</option></select></label>
      <div class="detail-grid">
        <article><h3>因子与词条</h3><ol><li v-for="item in (preview.share?.sigils || [])" :key="`${item.index}-${item.hash}`">{{ formatTrait(item) }}</li></ol></article>
        <article><h3>技能</h3><ol><li v-for="item in (preview.share?.skills || [])" :key="item.hash">{{ item.name || item.hash }}</li></ol></article>
        <article><h3>召唤石</h3><ol><li v-for="item in (preview.share?.summons || [])" :key="item.typeHash">{{ item.name }} · {{ item.mainTraitName }} Lv.{{ item.mainTraitLevel }}</li></ol></article>
        <article><h3>上限突破</h3><ol><li v-for="item in (preview.share?.overLimit || [])" :key="item.index">{{ formatOverlimit(item) }}</li></ol></article>
        <article><h3>专精节点</h3><ol><li v-for="hash in (preview.share?.masteryHashes || [])" :key="hash">{{ hash }}</li></ol></article>
      </div>
    </section>

    <section v-if="portableJSON" class="panel json-panel">
      <div class="panel-title"><span>3</span><div><h2>复制 JSON</h2><p>这个 JSON 可以直接交给 兼容的 GBFR 配装导入功能</p></div></div>
      <textarea v-model="portableJSON" rows="12" spellcheck="false" readonly />
      <div class="button-row"><button class="secondary" @click="copyJSON">复制 JSON</button><button class="secondary" @click="downloadJSON">下载 JSON 文件</button></div>
    </section>

    <section v-if="preview && preview.context && preview.draft" class="panel write-panel">
      <div class="panel-title"><span>4</span><div><h2>导入存档</h2><p>建议先写入副本，确认游戏正常后再覆盖原存档</p></div></div>
      <div class="button-row"><button class="secondary" :disabled="busy || !canWrite" @click="writeBuild(true)">写入副本</button><button class="danger" :disabled="busy || !canWrite" @click="writeBuild(false)">覆盖原存档</button></div>
    </section>

    <p v-if="status" class="status success">{{ status }}</p>
    <p v-if="error" class="status error">{{ error }}</p>
    <footer>请在写入前完全退出游戏，并保留原存档备份。</footer>
  </main>
</template>

<style scoped>
:global(*){box-sizing:border-box}:global(html),:global(body),:global(#app){margin:0;min-height:100%;background:#081121;color:#edf5ff;font-family:"Segoe UI","Microsoft YaHei",sans-serif}:global(body){overflow-y:auto}
.app-shell{width:min(980px,100%);margin:0 auto;padding:34px 28px 50px}.hero{display:flex;justify-content:space-between;gap:24px;align-items:flex-start;margin-bottom:24px}.eyebrow{margin:0 0 8px;color:#48d7ff;font-size:11px;letter-spacing:.2em}.hero h1{margin:0;font-size:32px;letter-spacing:.02em}.subtitle{margin:10px 0 0;color:#8da2bd}.update-box{display:flex;align-items:center;gap:9px;flex-wrap:wrap;justify-content:flex-end;color:#8095ad;font-size:12px}.panel{margin-top:16px;padding:22px;border:1px solid rgba(106,169,220,.18);border-radius:18px;background:linear-gradient(135deg,rgba(15,35,63,.96),rgba(10,22,42,.96));box-shadow:0 16px 44px rgba(0,0,0,.18)}.panel-title{display:flex;align-items:flex-start;gap:12px;margin-bottom:18px}.panel-title>span{display:grid;place-items:center;width:28px;height:28px;border-radius:50%;background:#20b8e8;color:#061321;font-weight:800}.panel-title h2{margin:0;font-size:18px}.panel-title p{margin:4px 0 0;color:#7e95af;font-size:12px}label{display:flex;flex-direction:column;gap:7px;margin:13px 0;color:#9cb2ca;font-size:12px}input,select,textarea{width:100%;border:1px solid rgba(128,174,219,.2);border-radius:10px;background:#07101e;color:#eaf5ff;padding:11px 12px;font:inherit;font-size:13px;outline:none}input:focus,select:focus,textarea:focus{border-color:#29c6f3;box-shadow:0 0 0 3px rgba(41,198,243,.1)}textarea{resize:vertical;line-height:1.45;font-family:Consolas,"Cascadia Code",monospace;font-size:11px}.primary,.secondary,.danger,.ghost,.update-button{border-radius:10px;border:1px solid transparent;padding:10px 14px;font:600 13px inherit;cursor:pointer}.primary{margin-top:8px;background:linear-gradient(135deg,#16b9e9,#5367ff);color:#fff}.secondary{background:rgba(57,132,192,.18);border-color:rgba(96,181,238,.35);color:#9bddff}.danger{background:rgba(229,75,102,.16);border-color:rgba(255,117,140,.45);color:#ff9dac}.ghost{padding:7px 10px;background:transparent;border-color:rgba(128,174,219,.2);color:#9ab0c9}.update-button{padding:7px 10px;background:#1d9d75;color:white}.button-row{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}.summary-row{display:grid;grid-template-columns:repeat(5,1fr);gap:10px;margin-bottom:18px}.summary-row>div{padding:12px;border-radius:12px;background:rgba(72,215,255,.07)}small{display:block;color:#7790aa;font-size:11px;margin-bottom:5px}strong{font-size:14px}.detail-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;margin-top:18px}.detail-grid article{min-width:0;padding:14px;border:1px solid rgba(117,164,205,.13);border-radius:13px;background:rgba(0,10,24,.22)}h3{margin:0 0 9px;color:#8fdfff;font-size:14px}ol{margin:0;padding-left:20px;color:#b8c8d9;font-size:12px;line-height:1.65;max-height:180px;overflow:auto}.warning{margin:10px 0;padding:11px 13px;border-left:3px solid #f6bd55;border-radius:8px;background:rgba(246,189,85,.08);color:#ffe3a1;font-size:12px;line-height:1.5}.status{margin:16px 0 0;padding:12px 14px;border-radius:10px;font-size:13px}.success{background:rgba(42,190,137,.11);color:#9cf2ce}.error{background:rgba(239,83,105,.12);color:#ffadb9}footer{margin-top:22px;color:#657d99;font-size:11px;text-align:center}@media(max-width:720px){.app-shell{padding:22px 14px 36px}.hero{display:block}.update-box{justify-content:flex-start;margin-top:18px}.summary-row{grid-template-columns:repeat(2,1fr)}.detail-grid{grid-template-columns:1fr}}
</style>
