"""Build all 12 web/locales/*.json packs from Python source modules and audit en-US coverage."""
import json
import re
from pathlib import Path

from data_cjk import JA_JP, KO_KR, ZH_TW
from data_en_zh import EN_US
from data_eu_east_ar import AR_SA, IT_IT, RU_RU
from data_eu_west import DE_DE, ES_ES, FR_FR, PT_BR

ROOT = Path(__file__).resolve().parents[2]
OUT_DIR = ROOT / "web" / "locales"
OUT_DIR.mkdir(parents=True, exist_ok=True)

PACKS = [
    ("en-US", {"code": "en-US", "nativeName": "English (US)", "short": "EN", "dir": "ltr"}, EN_US),
    ("zh-CN", {"code": "zh-CN", "nativeName": "简体中文", "short": "简中", "dir": "ltr"}, {"phrases": {}, "patterns": []}),
    ("zh-TW", {"code": "zh-TW", "nativeName": "繁體中文（台灣）", "short": "繁中", "dir": "ltr"}, ZH_TW),
    ("ja-JP", {"code": "ja-JP", "nativeName": "日本語", "short": "JA", "dir": "ltr"}, JA_JP),
    ("ko-KR", {"code": "ko-KR", "nativeName": "한국어", "short": "KO", "dir": "ltr"}, KO_KR),
    ("de-DE", {"code": "de-DE", "nativeName": "Deutsch", "short": "DE", "dir": "ltr"}, DE_DE),
    ("fr-FR", {"code": "fr-FR", "nativeName": "Français", "short": "FR", "dir": "ltr"}, FR_FR),
    ("es-ES", {"code": "es-ES", "nativeName": "Español", "short": "ES", "dir": "ltr"}, ES_ES),
    ("pt-BR", {"code": "pt-BR", "nativeName": "Português (Brasil)", "short": "PT", "dir": "ltr"}, PT_BR),
    ("ru-RU", {"code": "ru-RU", "nativeName": "Русский", "short": "RU", "dir": "ltr"}, RU_RU),
    ("it-IT", {"code": "it-IT", "nativeName": "Italiano", "short": "IT", "dir": "ltr"}, IT_IT),
    ("ar-SA", {"code": "ar-SA", "nativeName": "العربية", "short": "AR", "dir": "rtl"}, AR_SA),
]

SWITCH_LANG_LABEL = {
    "en-US": "Switch Language",
    "zh-TW": "切換語言",
    "ja-JP": "言語を切り替え",
    "ko-KR": "언어 변경",
    "de-DE": "Sprache wechseln",
    "fr-FR": "Changer de langue",
    "es-ES": "Cambiar idioma",
    "pt-BR": "Alterar idioma",
    "ru-RU": "Сменить язык",
    "it-IT": "Cambia lingua",
    "ar-SA": "تغيير اللغة",
}

UPDATE_PHRASES = {
    "en-US": {
        "发现新版本，点击更新": "Update available — click to update",
        "发现新版本": "Update Available",
        "当前版本": "Current Version",
        "最新版本": "Latest Version",
        "更新说明": "Release Notes",
        "稍后提醒": "Later",
        "前往 GitHub 查看": "View on GitHub",
        "立即下载并更新": "Update & Restart",
        "正在从 GitHub 下载更新…": "Downloading update from GitHub…",
        "下载完成，正在替换并自动重启…": "Download complete — installing and restarting…",
        "暂无详细更新说明。": "No release notes provided.",
        "下载失败": "Download failed",
        "启动更新失败": "Failed to start update",
    },
    "zh-TW": {
        "发现新版本，点击更新": "發現新版本，點擊更新",
        "发现新版本": "發現新版本",
        "当前版本": "目前版本",
        "最新版本": "最新版本",
        "更新说明": "更新說明",
        "稍后提醒": "稍後提醒",
        "前往 GitHub 查看": "前往 GitHub 檢視",
        "立即下载并更新": "立即下載並更新",
        "正在从 GitHub 下载更新…": "正在從 GitHub 下載更新…",
        "下载完成，正在替换并自动重启…": "下載完成，正在替換並自動重啟…",
        "暂无详细更新说明。": "暫無詳細更新說明。",
        "下载失败": "下載失敗",
        "启动更新失败": "啟動更新失敗",
    },
    "ja-JP": {
        "发现新版本，点击更新": "新しいバージョンがあります（クリックして更新）",
        "发现新版本": "アップデートがあります",
        "当前版本": "現在のバージョン",
        "最新版本": "最新バージョン",
        "更新说明": "リリースノート",
        "稍后提醒": "あとで",
        "前往 GitHub 查看": "GitHub で見る",
        "立即下载并更新": "ダウンロードして更新",
        "正在从 GitHub 下载更新…": "GitHub からダウンロード中…",
        "下载完成，正在替换并自动重启…": "ダウンロード完了・再起動して適用します…",
        "暂无详细更新说明。": "リリースノートはありません。",
        "下载失败": "ダウンロード失敗",
        "启动更新失败": "更新を開始できませんでした",
    },
    "ko-KR": {
        "发现新版本，点击更新": "새 버전이 있습니다 (클릭하여 업데이트)",
        "发现新版本": "업데이트 가능",
        "当前版本": "현재 버전",
        "最新版本": "최신 버전",
        "更新说明": "릴리스 노트",
        "稍后提醒": "나중에",
        "前往 GitHub 查看": "GitHub에서 보기",
        "立即下载并更新": "다운로드 및 재시작",
        "正在从 GitHub 下载更新…": "GitHub에서 다운로드 중…",
        "下载完成，正在替换并自动重启…": "다운로드 완료 — 설치 후 자동으로 재시작합니다…",
        "暂无详细更新说明。": "릴리스 노트가 없습니다.",
        "下载失败": "다운로드 실패",
        "启动更新失败": "업데이트 시작 실패",
    },
    "de-DE": {
        "发现新版本，点击更新": "Update verfügbar – zum Aktualisieren klicken",
        "发现新版本": "Update verfügbar",
        "当前版本": "Installierte Version",
        "最新版本": "Neueste Version",
        "更新说明": "Änderungen",
        "稍后提醒": "Später",
        "前往 GitHub 查看": "Auf GitHub ansehen",
        "立即下载并更新": "Laden & neu starten",
        "正在从 GitHub 下载更新…": "Update wird von GitHub geladen…",
        "下载完成，正在替换并自动重启…": "Fertig – wird installiert und neu gestartet…",
        "暂无详细更新说明。": "Keine Versionshinweise vorhanden.",
        "下载失败": "Download fehlgeschlagen",
        "启动更新失败": "Update konnte nicht gestartet werden",
    },
    "fr-FR": {
        "发现新版本，点击更新": "Mise à jour disponible — cliquer pour installer",
        "发现新版本": "Mise à jour disponible",
        "当前版本": "Version actuelle",
        "最新版本": "Dernière version",
        "更新说明": "Notes de version",
        "稍后提醒": "Plus tard",
        "前往 GitHub 查看": "Voir sur GitHub",
        "立即下载并更新": "Télécharger et redémarrer",
        "正在从 GitHub 下载更新…": "Téléchargement depuis GitHub…",
        "下载完成，正在替换并自动重启…": "Terminé — installation et redémarrage…",
        "暂无详细更新说明。": "Aucune note de version.",
        "下载失败": "Échec du téléchargement",
        "启动更新失败": "Impossible de lancer la mise à jour",
    },
    "es-ES": {
        "发现新版本，点击更新": "Actualización disponible — haz clic para actualizar",
        "发现新版本": "Actualización disponible",
        "当前版本": "Versión actual",
        "最新版本": "Última versión",
        "更新说明": "Novedades",
        "稍后提醒": "Más tarde",
        "前往 GitHub 查看": "Ver en GitHub",
        "立即下载并更新": "Actualizar y reiniciar",
        "正在从 GitHub 下载更新…": "Descargando desde GitHub…",
        "下载完成，正在替换并自动重启…": "Descarga lista — instalando y reiniciando…",
        "暂无详细更新说明。": "Sin notas de versión.",
        "下载失败": "Error al descargar",
        "启动更新失败": "No se pudo iniciar la actualización",
    },
    "pt-BR": {
        "发现新版本，点击更新": "Atualização disponível — clique para atualizar",
        "发现新版本": "Atualização disponível",
        "当前版本": "Versão atual",
        "最新版本": "Versão mais recente",
        "更新说明": "Novidades",
        "稍后提醒": "Depois",
        "前往 GitHub 查看": "Ver no GitHub",
        "立即下载并更新": "Baixar e reiniciar",
        "正在从 GitHub 下载更新…": "Baixando do GitHub…",
        "下载完成，正在替换并自动重启…": "Concluído — instalando e reiniciando…",
        "暂无详细更新说明。": "Sem notas de versão.",
        "下载失败": "Falha no download",
        "启动更新失败": "Falha ao iniciar atualização",
    },
    "ru-RU": {
        "发现新版本，点击更新": "Доступно обновление — нажмите для установки",
        "发现新版本": "Доступно обновление",
        "当前版本": "Текущая версия",
        "最新版本": "Новая версия",
        "更新说明": "Что нового",
        "稍后提醒": "Позже",
        "前往 GitHub 查看": "Открыть на GitHub",
        "立即下载并更新": "Обновить и перезапустить",
        "正在从 GitHub 下载更新…": "Загрузка обновления с GitHub…",
        "下载完成，正在替换并自动重启…": "Загружено — установка и перезапуск…",
        "暂无详细更新说明。": "Описание изменений отсутствует.",
        "下载失败": "Ошибка загрузки",
        "启动更新失败": "Не удалось запустить обновление",
    },
    "it-IT": {
        "发现新版本，点击更新": "Aggiornamento disponibile — clicca per aggiornare",
        "发现新版本": "Aggiornamento disponibile",
        "当前版本": "Versione attuale",
        "最新版本": "Ultima versione",
        "更新说明": "Note di rilascio",
        "稍后提醒": "Più tardi",
        "前往 GitHub 查看": "Vedi su GitHub",
        "立即下载并更新": "Scarica e riavvia",
        "正在从 GitHub 下载更新…": "Download da GitHub in corso…",
        "下载完成，正在替换并自动重启…": "Completato — installazione e riavvio…",
        "暂无详细更新说明。": "Nessuna nota di rilascio.",
        "下载失败": "Download fallito",
        "启动更新失败": "Impossibile avviare l'aggiornamento",
    },
    "ar-SA": {
        "发现新版本，点击更新": "يتوفر تحديث جديد — انقر للتحديث",
        "发现新版本": "يتوفر تحديث جديد",
        "当前版本": "الإصدار الحالي",
        "最新版本": "أحدث إصدار",
        "更新说明": "ملاحظات الإصدار",
        "稍后提醒": "لاحقاً",
        "前往 GitHub 查看": "عرض على GitHub",
        "立即下载并更新": "تحديث وإعادة التشغيل",
        "正在从 GitHub 下载更新…": "جارٍ التنزيل من GitHub…",
        "下载完成，正在替换并自动重启…": "اكتمل التنزيل — جارٍ التثبيت وإعادة التشغيل…",
        "暂无详细更新说明。": "لا توجد ملاحظات إصدار.",
        "下载失败": "فشل التنزيل",
        "启动更新失败": "تعذّر بدء التحديث",
    },
}

UPDATE_PATTERNS = {
    "en-US": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Update $1 available — click to update"},
    "zh-TW": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "發現新版本 $1，點擊更新"},
    "ja-JP": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "新バージョン $1 が利用可能（クリックで更新）"},
    "ko-KR": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "새 버전 $1 사용 가능 (클릭하여 업데이트)"},
    "de-DE": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Update $1 verfügbar – zum Aktualisieren klicken"},
    "fr-FR": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Mise à jour $1 disponible — cliquer pour installer"},
    "es-ES": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Actualización $1 disponible — clic para actualizar"},
    "pt-BR": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Atualização $1 disponível — clique para atualizar"},
    "ru-RU": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Доступна версия $1 — нажмите для обновления"},
    "it-IT": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "Aggiornamento $1 disponibile — clicca per aggiornare"},
    "ar-SA": {"re": "^发现新版本 (v?[\\w.\\-]+)，点击更新$", "out": "يتوفر الإصدار $1 — انقر للتحديث"},
}

for code, meta, data in PACKS:
    phrases = dict(data.get("phrases", {}))
    patterns = list(data.get("patterns", []))
    if code in SWITCH_LANG_LABEL:
        phrases["切换语言"] = SWITCH_LANG_LABEL[code]
    if code in UPDATE_PHRASES:
        phrases.update(UPDATE_PHRASES[code])
    if code in UPDATE_PATTERNS:
        patterns.append(UPDATE_PATTERNS[code])
    payload = {
        "meta": meta,
        "ui": {},
        "phrases": phrases,
        "patterns": patterns,
    }
    dst = OUT_DIR / f"{code}.json"
    dst.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"Wrote {dst.name}: {len(payload['phrases'])} phrases, {len(payload['patterns'])} patterns")

# Optional audit when AUDIT_STRINGS_JSON env var points to an extracted-strings JSON file
import os
ext_env = os.environ.get("AUDIT_STRINGS_JSON", "").strip()
ext_path = Path(ext_env) if ext_env else None
if ext_path and ext_path.exists():
    ext = json.loads(ext_path.read_text(encoding="utf-8"))
    en_phrases = EN_US["phrases"]
    en_pats = [re.compile(p["re"]) for p in EN_US["patterns"]]

    def covered(s: str) -> bool:
        if s in en_phrases:
            return True
        return any(r.match(s) for r in en_pats)

    miss_texts = [s for s in ext["html_texts"] if not covered(s)]
    miss_attrs = [s for s in ext["html_attrs"] if not covered(s)]
    print(f"\nAudit en-US: missing html_texts={len(miss_texts)}, missing html_attrs={len(miss_attrs)}")
    for s in miss_texts[:25]:
        print("  MISS TEXT:", repr(s))
    for s in miss_attrs[:25]:
        print("  MISS ATTR:", repr(s))
