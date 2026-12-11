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

PEN_PHRASES = {
    "en-US": {
        "画笔": "Brush",
        "自由画笔 / 手写（可画线或写字，P）": "Freehand Brush / Write (P)",
        "自由画笔 / 手写": "Freehand Brush / Write",
    },
    "zh-TW": {
        "画笔": "畫筆",
        "自由画笔 / 手写（可画线或写字，P）": "自由畫筆 / 手寫（可畫線或寫字，P）",
        "自由画笔 / 手写": "自由畫筆 / 手寫",
    },
    "ja-JP": {
        "画笔": "ブラシ",
        "自由画笔 / 手写（可画线或写字，P）": "フリーハンドペン / 手書き (P)",
        "自由画笔 / 手写": "フリーハンドペン / 手書き",
    },
    "ko-KR": {
        "画笔": "브러시",
        "自由画笔 / 手写（可画线或写字，P）": "자유 브러시 / 손글씨 (P)",
        "自由画笔 / 手写": "자유 브러시 / 손글씨",
    },
    "de-DE": {
        "画笔": "Pinsel",
        "自由画笔 / 手写（可画线或写字，P）": "Freihandpinsel / Handschrift (P)",
        "自由画笔 / 手写": "Freihandpinsel / Handschrift",
    },
    "fr-FR": {
        "画笔": "Pinceau",
        "自由画笔 / 手写（可画线或写字，P）": "Pinceau libre / Écriture (P)",
        "自由画笔 / 手写": "Pinceau libre / Écriture",
    },
    "es-ES": {
        "画笔": "Pincel",
        "自由画笔 / 手写（可画线或写字，P）": "Pincel libre / Escritura a mano (P)",
        "自由画笔 / 手写": "Pincel libre / Escritura a mano",
    },
    "pt-BR": {
        "画笔": "Pincel",
        "自由画笔 / 手写（可画线或写字，P）": "Pincel livre / Escrita manual (P)",
        "自由画笔 / 手写": "Pincel livre / Escrita manual",
    },
    "ru-RU": {
        "画笔": "Кисть",
        "自由画笔 / 手写（可画线或写字，P）": "Свободная кисть / От руки (P)",
        "自由画笔 / 手写": "Свободная кисть / От руки",
    },
    "it-IT": {
        "画笔": "Pennello",
        "自由画笔 / 手写（可画线或写字，P）": "Pennello libero / Scrittura a mano (P)",
        "自由画笔 / 手写": "Pennello libero / Scrittura a mano",
    },
    "ar-SA": {
        "画笔": "فرشاة",
        "自由画笔 / 手写（可画线或写字，P）": "فرشاة حرة / كتابة يدوية (P)",
        "自由画笔 / 手写": "فرشاة حرة / كتابة يدوية",
    },
}

PROJ_MENU_PHRASES = {
    "en-US": {
        "最近保存的项目": "Recent Saved Projects",
        "打开与切换项目": "Open & Switch Projects",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "No matching projects — try \"Open Project Folder…\" or \"New Project\" above.",
    },
    "zh-TW": {
        "最近保存的项目": "最近儲存的專案",
        "打开与切换项目": "開啟與切換專案",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "沒有符合的專案，可點擊上方「開啟專案資料夾…」或「新增專案」。",
    },
    "ja-JP": {
        "最近保存的项目": "最近保存したプロジェクト",
        "打开与切换项目": "プロジェクトを開く・切り替え",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "一致するプロジェクトがありません。「フォルダを開く…」または「新規プロジェクト」をご利用ください。",
    },
    "ko-KR": {
        "最近保存的项目": "최근 저장된 프로젝트",
        "打开与切换项目": "프로젝트 열기 및 전환",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "일치하는 프로젝트가 없습니다. 위의 '폴더 열기…' 또는 '새 프로젝트'를 클릭하세요.",
    },
    "de-DE": {
        "最近保存的项目": "Zuletzt gespeicherte Projekte",
        "打开与切换项目": "Projekte öffnen & wechseln",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "Keine passenden Projekte — nutzen Sie oben „Projektordner öffnen…“ oder „Neues Projekt“.",
    },
    "fr-FR": {
        "最近保存的项目": "Projets récemment enregistrés",
        "打开与切换项目": "Ouvrir et changer de projet",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "Aucun projet correspondant — utilisez « Ouvrir un dossier… » ou « Nouveau projet » ci-dessus.",
    },
    "es-ES": {
        "最近保存的项目": "Proyectos guardados recientes",
        "打开与切换项目": "Abrir y cambiar de proyecto",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "No hay proyectos coincidentes — usa «Abrir carpeta…» o «Nuevo proyecto» arriba.",
    },
    "pt-BR": {
        "最近保存的项目": "Projetos salvos recentemente",
        "打开与切换项目": "Abrir e alternar projetos",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "Nenhum projeto encontrado — use “Abrir pasta do projeto…” ou “Novo projeto” acima.",
    },
    "ru-RU": {
        "最近保存的项目": "Недавно сохранённые проекты",
        "打开与切换项目": "Открыть и переключить проект",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "Проекты не найдены — нажмите «Открыть папку проекта…» или «Новый проект» выше.",
    },
    "it-IT": {
        "最近保存的项目": "Progetti salvati di recente",
        "打开与切换项目": "Apri e cambia progetto",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "Nessun progetto trovato — usa «Apri cartella progetto…» o «Nuovo progetto» sopra.",
    },
    "ar-SA": {
        "最近保存的项目": "المشاريع المحفوظة مؤخراً",
        "打开与切换项目": "فتح وتبديل المشاريع",
        "没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。": "لا توجد مشاريع مطابقة — استخدم «فتح مجلد مشروع…» أو «مشروع جديد» أعلاه.",
    },
}

TABLE_RESIZE_PHRASES = {
    "en-US": {
        "拖拽调整表格宽度": "Drag to resize table width",
        "拖拽调整表格高度": "Drag to resize table height",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Drag to resize table freely (Hold Shift to scale)",
        "拖拽调整列宽": "Drag to resize column width",
        "拖拽调整行高": "Drag to resize row height",
    },
    "zh-TW": {
        "拖拽调整表格宽度": "拖曳調整表格寬度",
        "拖拽调整表格高度": "拖曳調整表格高度",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "拖曳自由調整表格寬高（按住 Shift 等比例縮放）",
        "拖拽调整列宽": "拖曳調整欄寬",
        "拖拽调整行高": "拖曳調整列高",
    },
    "ja-JP": {
        "拖拽调整表格宽度": "ドラッグして表の幅を変更",
        "拖拽调整表格高度": "ドラッグして表の高さを変更",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "ドラッグで表のサイズを自由変更（Shiftで等比拡大縮小）",
        "拖拽调整列宽": "ドラッグして列幅を変更",
        "拖拽调整行高": "ドラッグして行の高さを変更",
    },
    "ko-KR": {
        "拖拽调整表格宽度": "드래그하여 표 너비 조절",
        "拖拽调整表格高度": "드래그하여 표 높이 조절",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "드래그하여 표 크기 자유 조절 (Shift 누르면 비율 확대/축소)",
        "拖拽调整列宽": "드래그하여 열 너비 조절",
        "拖拽调整行高": "드래그하여 행 높이 조절",
    },
    "de-DE": {
        "拖拽调整表格宽度": "Ziehen für Tabellenbreite",
        "拖拽调整表格高度": "Ziehen für Tabellenhöhe",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Ziehen für freie Größe (Umschalt für proportionales Skalieren)",
        "拖拽调整列宽": "Ziehen für Spaltenbreite",
        "拖拽调整行高": "Ziehen für Zeilenhöhe",
    },
    "fr-FR": {
        "拖拽调整表格宽度": "Glisser pour ajuster la largeur",
        "拖拽调整表格高度": "Glisser pour ajuster la hauteur",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Redimensionner librement (Maj pour mise à l'échelle)",
        "拖拽调整列宽": "Glisser pour ajuster la largeur de colonne",
        "拖拽调整行高": "Glisser pour ajuster la hauteur de ligne",
    },
    "es-ES": {
        "拖拽调整表格宽度": "Arrastra para ajustar el ancho",
        "拖拽调整表格高度": "Arrastra para ajustar el alto",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Redimensionar libremente (Mayús para escalar)",
        "拖拽调整列宽": "Arrastra para ajustar el ancho de columna",
        "拖拽调整行高": "Arrastra para ajustar el alto de fila",
    },
    "pt-BR": {
        "拖拽调整表格宽度": "Arraste para ajustar a largura",
        "拖拽调整表格高度": "Arraste para ajustar a altura",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Redimensionar livremente (Shift para escalar)",
        "拖拽调整列宽": "Arraste para ajustar a largura da coluna",
        "拖拽调整行高": "Arraste para ajustar a altura da linha",
    },
    "ru-RU": {
        "拖拽调整表格宽度": "Потяните для изменения ширины",
        "拖拽调整表格高度": "Потяните для изменения высоты",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Свободное изменение размера (Shift — масштаб)",
        "拖拽调整列宽": "Потяните для ширины столбца",
        "拖拽调整行高": "Потяните для высоты строки",
    },
    "it-IT": {
        "拖拽调整表格宽度": "Trascina per larghezza tabella",
        "拖拽调整表格高度": "Trascina per altezza tabella",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "Ridimensiona liberamente (Maiusc per scalare)",
        "拖拽调整列宽": "Trascina per larghezza colonna",
        "拖拽调整行高": "Trascina per altezza riga",
    },
    "ar-SA": {
        "拖拽调整表格宽度": "اسحب لتغيير عرض الجدول",
        "拖拽调整表格高度": "اسحب لتغيير ارتفاع الجدول",
        "拖拽自由调整表格宽高（按住 Shift 等比缩放）": "اسحب لتغيير الأبعاد بحرية (Shift للتكبير المتناسب)",
        "拖拽调整列宽": "اسحب لتغيير عرض العمود",
        "拖拽调整行高": "اسحب لتغيير ارتفاع الصف",
    },
}

BLANK_PAGE_PHRASES = {
    "en-US": {
        "新建空白页": "New Blank Page",
        "新建空白页 (Shift+N)": "New Blank Page (Shift+N)",
        "空白页": "Blank Page",
    },
    "zh-TW": {
        "新建空白页": "新建空白頁",
        "新建空白页 (Shift+N)": "新建空白頁 (Shift+N)",
        "空白页": "空白頁",
    },
    "ja-JP": {
        "新建空白页": "空白ページを作成",
        "新建空白页 (Shift+N)": "空白ページを作成 (Shift+N)",
        "空白页": "空白ページ",
    },
    "ko-KR": {
        "新建空白页": "빈 페이지 만들기",
        "新建空白页 (Shift+N)": "빈 페이지 만들기 (Shift+N)",
        "空白页": "빈 페이지",
    },
    "de-DE": {
        "新建空白页": "Neue leere Seite",
        "新建空白页 (Shift+N)": "Neue leere Seite (Umschalt+N)",
        "空白页": "Leere Seite",
    },
    "fr-FR": {
        "新建空白页": "Nouvelle page vierge",
        "新建空白页 (Shift+N)": "Nouvelle page vierge (Maj+N)",
        "空白页": "Page vierge",
    },
    "es-ES": {
        "新建空白页": "Nueva página en blanco",
        "新建空白页 (Shift+N)": "Nueva página en blanco (Mayús+N)",
        "空白页": "Página en blanco",
    },
    "pt-BR": {
        "新建空白页": "Nova página em branco",
        "新建空白页 (Shift+N)": "Nova página em branco (Shift+N)",
        "空白页": "Página em branco",
    },
    "ru-RU": {
        "新建空白页": "Новая пустая страница",
        "新建空白页 (Shift+N)": "Новая пустая страница (Shift+N)",
        "空白页": "Пустая страница",
    },
    "it-IT": {
        "新建空白页": "Nuova pagina vuota",
        "新建空白页 (Shift+N)": "Nuova pagina vuota (Maiusc+N)",
        "空白页": "Pagina vuota",
    },
    "ar-SA": {
        "新建空白页": "صفحة فارغة جديدة",
        "新建空白页 (Shift+N)": "صفحة فارغة جديدة (Shift+N)",
        "空白页": "صفحة فارغة",
    },
}

BLANK_PAGE_PATTERNS = {
    "en-US": [
        {"re": r"^已新建空白页「(.+)」$", "out": r'Created blank page "$1"'},
        {"re": r"^新建空白页失败：(.+)$", "out": r"Failed to create blank page: $1"},
    ],
    "zh-TW": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"已新建空白頁「$1」"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"新建空白頁失敗：$1"},
    ],
    "ja-JP": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"空白ページ「$1」を作成しました"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"空白ページの作成に失敗しました：$1"},
    ],
    "ko-KR": [
        {"re": r"^已新建空白页「(.+)」$", "out": r'빈 페이지 "$1"을(를) 만들었습니다'},
        {"re": r"^新建空白页失败：(.+)$", "out": r"빈 페이지 만들기 실패: $1"},
    ],
    "de-DE": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"Leere Seite „$1“ erstellt"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"Leere Seite konnte nicht erstellt werden: $1"},
    ],
    "fr-FR": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"Page vierge « $1 » créée"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"Échec de création de la page vierge : $1"},
    ],
    "es-ES": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"Página en blanco «$1» creada"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"No se pudo crear la página en blanco: $1"},
    ],
    "pt-BR": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"Página em branco «$1» criada"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"Falha ao criar página em branco: $1"},
    ],
    "ru-RU": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"Создана пустая страница «$1»"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"Не удалось создать пустую страницу: $1"},
    ],
    "it-IT": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"Pagina vuota «$1» creata"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"Impossibile creare la pagina vuota: $1"},
    ],
    "ar-SA": [
        {"re": r"^已新建空白页「(.+)」$", "out": r"تم إنشاء صفحة فارغة «$1»"},
        {"re": r"^新建空白页失败：(.+)$", "out": r"فشل إنشاء الصفحة الفارغة: $1"},
    ],
}

BOARD_PAN_PHRASES = {
    "en-US": {
        "抓手": "Hand",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Hand tool: drag canvas to pan, release to return to Select (Tip: hold Space + drag anytime)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Hand tool active: drag to pan canvas, release to return to Select (or hold Space + drag anytime)",
    },
    "zh-TW": {
        "抓手": "抓手",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "抓手拖曳畫布（放開自動切回選取；也可按住 空白鍵 + 滑鼠左鍵 直接抓畫布）",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "抓手模式：按住滑鼠拖曳畫布，放開自動切回選取（也可按住 空白鍵 + 滑鼠左鍵 抓取）",
    },
    "ja-JP": {
        "抓手": "手のひら",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "手のひらツール（離すと選択に戻る／Space＋ドラッグでも移動可）",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "手のひらモード：ドラッグで移動、離すと選択に戻ります（Space＋ドラッグも可）",
    },
    "ko-KR": {
        "抓手": "손바닥",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "손바닥 도구(드래그 이동, 놓으면 선택 복귀 · Space + 드래그도 가능)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "손바닥 모드: 드래그하여 캔버스를 이동하고 놓으면 선택으로 돌아갑니다(Space + 드래그 가능)",
    },
    "de-DE": {
        "抓手": "Hand",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Hand-Werkzeug: Ziehen zum Verschieben, Loslassen kehrt zur Auswahl zurück (oder Leertaste + Ziehen)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Hand-Modus: Ziehen zum Verschieben, beim Loslassen zurück zur Auswahl (oder Leertaste + Ziehen)",
    },
    "fr-FR": {
        "抓手": "Main",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Outil Main : faites glisser pour déplacer, relâchez pour revenir à Sélection (ou Espace + glisser)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Mode Main : faites glisser le canevas, relâchez pour revenir à Sélection (ou Espace + glisser)",
    },
    "es-ES": {
        "抓手": "Mano",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Herramienta Mano: arrastra para mover, suelta para volver a Selección (o Espacio + arrastrar)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Modo Mano: arrastra el lienzo y suelta para volver a Selección (o Espacio + arrastrar)",
    },
    "pt-BR": {
        "抓手": "Mão",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Ferramenta Mão: arraste para mover e solte para voltar à Seleção (ou Espaço + arrastar)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Modo Mão: arraste a tela e solte para voltar à Seleção (ou Espaço + arrastar)",
    },
    "ru-RU": {
        "抓手": "Рука",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Инструмент «Рука»: перетащите холст и отпустите для возврата (или Пробел + перетаскивание)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Режим «Рука»: перетащите холст и отпустите для возврата к выбору (или Пробел + мышь)",
    },
    "it-IT": {
        "抓手": "Mano",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "Strumento Mano: trascina per spostare, rilascia per tornare a Selezione (o Spazio + trascina)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "Modalità Mano: trascina l'area, rilascia per tornare a Selezione (o Spazio + trascina)",
    },
    "ar-SA": {
        "抓手": "يد التحريك",
        "抓手拖拽画布（松开自动回到选择；也可按住 空格 + 鼠标左键 直接抓画布）": "أداة اليد: اسحب لتحريك اللوحة وأفلت للعودة للتحديد (أو اضغط مسافة + السحب)",
        "抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）": "وضع اليد: اسحب لتحريك اللوحة وأفلت للعودة للتحديد (أو مسافة + السحب بالماوس)",
    },
}

EXPORT_MENU_PHRASES = {
    "en-US": {
        "打开导出目录与文件夹": "Open export folder & project directory",
        "打开导出目录与另存选项": "Open export folder & Save As options",
        "打开导出目录": "Open Export Folder",
        "打开项目文件夹": "Open Project Folder",
        "另存为 PNG…": "Save As PNG…",
    },
    "zh-TW": {
        "打开导出目录与文件夹": "開啟匯出目錄與專案資料夾",
        "打开导出目录与另存选项": "開啟匯出目錄與另存選項",
        "打开导出目录": "開啟匯出目錄",
        "打开项目文件夹": "開啟專案資料夾",
        "另存为 PNG…": "另存新檔 PNG…",
    },
    "ja-JP": {
        "打开导出目录与文件夹": "書き出しフォルダとプロジェクトフォルダを開く",
        "打开导出目录与另存选项": "書き出しフォルダと別名保存オプション",
        "打开导出目录": "書き出しフォルダを開く",
        "打开项目文件夹": "プロジェクトフォルダを開く",
        "另存为 PNG…": "別名で PNG 保存…",
    },
    "ko-KR": {
        "打开导出目录与文件夹": "내보내기 폴더 및 프로젝트 폴더 열기",
        "打开导出目录与另存选项": "내보내기 폴더 및 다른 이름으로 저장 옵션",
        "打开导出目录": "내보내기 폴더 열기",
        "打开项目文件夹": "프로젝트 폴더 열기",
        "另存为 PNG…": "PNG 다른 이름으로 저장…",
    },
    "de-DE": {
        "打开导出目录与文件夹": "Exportordner & Projektordner öffnen",
        "打开导出目录与另存选项": "Exportordner & Optionen zum Speichern unter",
        "打开导出目录": "Exportordner öffnen",
        "打开项目文件夹": "Projektordner öffnen",
        "另存为 PNG…": "Als PNG speichern unter…",
    },
    "fr-FR": {
        "打开导出目录与文件夹": "Ouvrir le dossier d'export et du projet",
        "打开导出目录与另存选项": "Ouvrir le dossier d'export et Enregistrer sous",
        "打开导出目录": "Ouvrir le dossier d'export",
        "打开项目文件夹": "Ouvrir le dossier du projet",
        "另存为 PNG…": "Enregistrer sous PNG…",
    },
    "es-ES": {
        "打开导出目录与文件夹": "Abrir carpeta de exportación y del proyecto",
        "打开导出目录与另存选项": "Abrir carpeta de exportación y Guardar como",
        "打开导出目录": "Abrir carpeta de exportación",
        "打开项目文件夹": "Abrir carpeta del proyecto",
        "另存为 PNG…": "Guardar como PNG…",
    },
    "pt-BR": {
        "打开导出目录与文件夹": "Abrir pasta de exportação e do projeto",
        "打开导出目录与另存选项": "Abrir pasta de exportação e Salvar como",
        "打开导出目录": "Abrir pasta de exportação",
        "打开项目文件夹": "Abrir pasta do projeto",
        "另存为 PNG…": "Salvar como PNG…",
    },
    "ru-RU": {
        "打开导出目录与文件夹": "Открыть папку экспорта и проекта",
        "打开导出目录与另存选项": "Открыть папку экспорта и «Сохранить как»",
        "打开导出目录": "Открыть папку экспорта",
        "打开项目文件夹": "Открыть папку проекта",
        "另存为 PNG…": "Сохранить как PNG…",
    },
    "it-IT": {
        "打开导出目录与文件夹": "Apri cartella esportazioni e progetto",
        "打开导出目录与另存选项": "Apri cartella esportazioni e Salva con nome",
        "打开导出目录": "Apri cartella esportazioni",
        "打开项目文件夹": "Apri cartella progetto",
        "另存为 PNG…": "Salva come PNG…",
    },
    "ar-SA": {
        "打开导出目录与文件夹": "فتح مجلد التصدير ومجلد المشروع",
        "打开导出目录与另存选项": "فتح مجلد التصدير وخيارات الحفظ باسم",
        "打开导出目录": "فتح مجلد التصدير",
        "打开项目文件夹": "فتح مجلد المشروع",
        "另存为 PNG…": "حفظ كـ PNG باسم…",
    },
}

FOCUS_MARQUEE_PHRASES = {
    "en-US": {
        "框选": "Box Select",
        "框选多个元素一起移动 (M)": "Marquee box select multiple items to move together (M)",
        "选择、框选与拖拽移动 (V)": "Select, drag-box select, and move items (V)",
    },
    "zh-TW": {
        "框选": "框選",
        "框选多个元素一起移动 (M)": "框選多個元素一起移動 (M)",
        "选择、框选与拖拽移动 (V)": "選擇、框選與拖曳移動 (V)",
    },
    "ja-JP": {
        "框选": "範囲選択",
        "框选多个元素一起移动 (M)": "複数要素を囲んでまとめて移動 (M)",
        "选择、框选与拖拽移动 (V)": "選択・範囲選択・ドラッグ移動 (V)",
    },
    "ko-KR": {
        "框选": "영역 선택",
        "框选多个元素一起移动 (M)": "여러 요소를 드래그해 한꺼번에 이동 (M)",
        "选择、框选与拖拽移动 (V)": "선택, 영역 선택 및 드래그 이동 (V)",
    },
    "de-DE": {
        "框选": "Rahmen",
        "框选多个元素一起移动 (M)": "Mehrere Elemente per Rahmen auswählen & verschieben (M)",
        "选择、框选与拖拽移动 (V)": "Auswählen, Rahmenauswahl & Verschieben (V)",
    },
    "fr-FR": {
        "框选": "Zone",
        "框选多个元素一起移动 (M)": "Sélectionner un cadre pour déplacer plusieurs éléments (M)",
        "选择、框选与拖拽移动 (V)": "Sélectionner, encadrer et déplacer (V)",
    },
    "es-ES": {
        "框选": "Marco",
        "框选多个元素一起移动 (M)": "Seleccionar por recuadro varios elementos para moverlos (M)",
        "选择、框选与拖拽移动 (V)": "Seleccionar, recuadrar y mover (V)",
    },
    "pt-BR": {
        "框选": "Caixa",
        "框选多个元素一起移动 (M)": "Selecionar em caixa vários itens para mover juntos (M)",
        "选择、框选与拖拽移动 (V)": "Selecionar, caixa de seleção e mover (V)",
    },
    "ru-RU": {
        "框选": "Рамка",
        "框选多个元素一起移动 (M)": "Выделить рамкой несколько элементов для перемещения (M)",
        "选择、框选与拖拽移动 (V)": "Выбор, рамка и перетаскивание (V)",
    },
    "it-IT": {
        "框选": "Riquadro",
        "框选多个元素一起移动 (M)": "Seleziona più elementi con riquadro per spostarli (M)",
        "选择、框选与拖拽移动 (V)": "Seleziona, riquadro e trascina (V)",
    },
    "ar-SA": {
        "框选": "تحديد بمربع",
        "框选多个元素一起移动 (M)": "تحديد عدة عناصر بمربع لتحريكها معاً (M)",
        "选择、框选与拖拽移动 (V)": "تحديد وسحب بمربع وتحريك العناصر (V)",
    },
}

ORB_SILENT_PHRASES = {
    "en-US": {
        "✓ 图片已收录": "✓ Image Saved",
        "✓ 图片收录到项目 (Enter)": "✓ Save to Project (Enter)",
        "✎ 收录并打开窗口": "✎ Save & Open Window",
        "滚动截图中…": "Scrolling…",
    },
    "zh-TW": {
        "✓ 图片已收录": "✓ 圖片已收錄",
        "✓ 图片收录到项目 (Enter)": "✓ 收錄到專案 (Enter)",
        "✎ 收录并打开窗口": "✎ 收錄並開啟視窗",
        "滚动截图中…": "捲動截圖中…",
    },
    "ja-JP": {
        "✓ 图片已收录": "✓ 画像を取り込みました",
        "✓ 图片收录到项目 (Enter)": "✓ プロジェクトに追加 (Enter)",
        "✎ 收录并打开窗口": "✎ 追加してウィンドウを開く",
        "滚动截图中…": "スクロール撮影中…",
    },
    "ko-KR": {
        "✓ 图片已收录": "✓ 이미지 저장됨",
        "✓ 图片收录到项目 (Enter)": "✓ 프로젝트에 추가 (Enter)",
        "✎ 收录并打开窗口": "✎ 추가 후 창 열기",
        "滚动截图中…": "스크롤 캡처 중…",
    },
    "de-DE": {
        "✓ 图片已收录": "✓ Bild erfasst",
        "✓ 图片收录到项目 (Enter)": "✓ Zum Projekt (Enter)",
        "✎ 收录并打开窗口": "✎ Hinzufügen & Öffnen",
        "滚动截图中…": "Scroll-Aufnahme…",
    },
    "fr-FR": {
        "✓ 图片已收录": "✓ Image ajoutée",
        "✓ 图片收录到项目 (Enter)": "✓ Ajouter au projet (Entrée)",
        "✎ 收录并打开窗口": "✎ Ajouter et ouvrir",
        "滚动截图中…": "Capture défilante…",
    },
    "es-ES": {
        "✓ 图片已收录": "✓ Imagen guardada",
        "✓ 图片收录到项目 (Enter)": "✓ Añadir al proyecto (Enter)",
        "✎ 收录并打开窗口": "✎ Añadir y abrir",
        "滚动截图中…": "Captura con scroll…",
    },
    "pt-BR": {
        "✓ 图片已收录": "✓ Imagem salva",
        "✓ 图片收录到项目 (Enter)": "✓ Salvar no projeto (Enter)",
        "✎ 收录并打开窗口": "✎ Salvar e abrir",
        "滚动截图中…": "Capturando rolagem…",
    },
    "ru-RU": {
        "✓ 图片已收录": "✓ Сохранено",
        "✓ 图片收录到项目 (Enter)": "✓ Добавить в проект (Enter)",
        "✎ 收录并打开窗口": "✎ Добавить и открыть",
        "滚动截图中…": "Прокрутка…",
    },
    "it-IT": {
        "✓ 图片已收录": "✓ Immagine salvata",
        "✓ 图片收录到项目 (Enter)": "✓ Aggiungi al progetto (Invio)",
        "✎ 收录并打开窗口": "✎ Aggiungi e apri",
        "滚动截图中…": "Cattura scorrimento…",
    },
    "ar-SA": {
        "✓ 图片已收录": "✓ تم حفظ الصورة",
        "✓ 图片收录到项目 (Enter)": "✓ إضافة للمشروع (Enter)",
        "✎ 收录并打开窗口": "✎ إضافة وفتح النافذة",
        "滚动截图中…": "التقاط بالتمرير…",
    },
}

FOCUS_COPY_CTX_PHRASES = {
    "en-US": {
        "复制合成图到剪贴板": "Copy Image to Clipboard",
        "粘贴": "Paste",
        "剪贴板暂无图片": "No image in clipboard",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Pasted as top sticker — drag, resize, or number it",
        "录制 GIF 动图（框选区域或点击窗口）": "Record GIF (drag region or click window)",
    },
    "zh-TW": {
        "复制合成图到剪贴板": "複製合成圖到剪貼簿",
        "粘贴": "貼上",
        "剪贴板暂无图片": "剪貼簿暫無圖片",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "已貼上為上層貼紙，可拖曳縮放與編號",
        "录制 GIF 动图（框选区域或点击窗口）": "錄製 GIF 動圖（框選區域或點選視窗）",
    },
    "ja-JP": {
        "复制合成图到剪贴板": "合成画像をクリップボードにコピー",
        "粘贴": "貼り付け",
        "剪贴板暂无图片": "クリップボードに画像がありません",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "ステッカーとして上に貼り付けました（拡大縮小・番号付け可）",
        "录制 GIF 动图（框选区域或点击窗口）": "GIF を録画（範囲ドラッグまたはウィンドウ選択）",
    },
    "ko-KR": {
        "复制合成图到剪贴板": "합성 이미지를 클립보드에 복사",
        "粘贴": "붙여넣기",
        "剪贴板暂无图片": "클립보드에 이미지가 없습니다",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "상단 스티커로 붙여넣었습니다 (크기 조절 및 번호 지정 가능)",
        "录制 GIF 动图（框选区域或点击窗口）": "GIF 녹화 (영역 드래그 또는 창 클릭)",
    },
    "de-DE": {
        "复制合成图到剪贴板": "Gesamtbild in Zwischenablage kopieren",
        "粘贴": "Einfügen",
        "剪贴板暂无图片": "Kein Bild in der Zwischenablage",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Als Sticker eingefügt – verschieben, skalieren & nummerieren",
        "录制 GIF 动图（框选区域或点击窗口）": "GIF aufnehmen (Bereich ziehen oder Fenster klicken)",
    },
    "fr-FR": {
        "复制合成图到剪贴板": "Copier l'image composée",
        "粘贴": "Coller",
        "剪贴板暂无图片": "Aucune image dans le presse-papiers",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Collé en autocollant supérieur (redimensionnable et numéroté)",
        "录制 GIF 动图（框选区域或点击窗口）": "Enregistrer un GIF (zone ou fenêtre)",
    },
    "es-ES": {
        "复制合成图到剪贴板": "Copiar imagen combinada",
        "粘贴": "Pegar",
        "剪贴板暂无图片": "No hay imagen en el portapapeles",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Pegado como sticker superior (arrastrable, escalable y numerable)",
        "录制 GIF 动图（框选区域或点击窗口）": "Grabar GIF (arrastrar área o elegir ventana)",
    },
    "pt-BR": {
        "复制合成图到剪贴板": "Copiar imagem combinada",
        "粘贴": "Colar",
        "剪贴板暂无图片": "Nenhuma imagem na área de transferência",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Colado como sticker superior (arraste, redimensione ou numere)",
        "录制 GIF 动图（框选区域或点击窗口）": "Gravar GIF (selecionar área ou janela)",
    },
    "ru-RU": {
        "复制合成图到剪贴板": "Копировать итоговое изображение",
        "粘贴": "Вставить",
        "剪贴板暂无图片": "В буфере обмена нет изображения",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Вставлено как стикер — можно двигать, масштабировать и нумеровать",
        "录制 GIF 动图（框选区域或点击窗口）": "Записать GIF (выделите область или окно)",
    },
    "it-IT": {
        "复制合成图到剪贴板": "Copia immagine composta",
        "粘贴": "Incolla",
        "剪贴板暂无图片": "Nessuna immagine negli appunti",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "Incollato come sticker in primo piano (ridimensionabile e numerabile)",
        "录制 GIF 动图（框选区域或点击窗口）": "Registra GIF (seleziona area o finestra)",
    },
    "ar-SA": {
        "复制合成图到剪贴板": "نسخ الصورة المدمجة للحافظة",
        "粘贴": "لصق",
        "剪贴板暂无图片": "لا توجد صورة في الحافظة",
        "已粘贴为上层贴纸，可拖拽缩放与编号": "تم اللصق كملصق علوي قابل للسحب والتحجيم والترقيم",
        "录制 GIF 动图（框选区域或点击窗口）": "تسجيل GIF (اسحب منطقة أو انقر نافذة)",
    },
}

GIF_ANNOTATE_PHRASES = {
    "en-US": {
        "暂停": "Pause",
        "播放": "Play",
        "暂停或播放 GIF 以便精准对位标注": "Pause or play GIF to align annotations precisely",
        "导出 GIF": "Export GIF",
        "另存为 GIF…": "Save As GIF…",
        "导出带标注动态 GIF": "Export Annotated GIF",
        "正在合成带标注动态 GIF…": "Composing annotated GIF…",
        "已导出带标注动态 GIF：": "Exported annotated GIF: ",
        "✓ GIF 已收录": "✓ GIF Saved",
        "已收录录制的 GIF 到当前项目": "Recorded GIF added to current project",
    },
    "zh-TW": {
        "暂停": "暫停",
        "播放": "播放",
        "暂停或播放 GIF 以便精准对位标注": "暫停或播放 GIF 以便精準對位標註",
        "导出 GIF": "匯出 GIF",
        "另存为 GIF…": "另存新檔 GIF…",
        "导出带标注动态 GIF": "匯出含標註動態 GIF",
        "正在合成带标注动态 GIF…": "正在合成含標註動態 GIF…",
        "已导出带标注动态 GIF：": "已匯出含標註動態 GIF：",
        "✓ GIF 已收录": "✓ GIF 已收錄",
        "已收录录制的 GIF 到当前项目": "已收錄錄製的 GIF 到目前專案",
    },
    "ja-JP": {
        "暂停": "一時停止",
        "播放": "再生",
        "暂停或播放 GIF 以便精准对位标注": "GIF を一時停止／再生して正確に注釈を配置",
        "导出 GIF": "GIF 保存",
        "另存为 GIF…": "別名で GIF 保存…",
        "导出带标注动态 GIF": "注釈付き GIF を書き出し",
        "正在合成带标注动态 GIF…": "注釈付き GIF を合成中…",
        "已导出带标注动态 GIF：": "注釈付き GIF を書き出しました：",
        "✓ GIF 已收录": "✓ GIF を取り込みました",
        "已收录录制的 GIF 到当前项目": "録画した GIF をプロジェクトに追加しました",
    },
    "ko-KR": {
        "暂停": "일시정지",
        "播放": "재생",
        "暂停或播放 GIF 以便精准对位标注": "정확한 주석 배치를 위해 GIF 일시정지/재생",
        "导出 GIF": "GIF 내보내기",
        "另存为 GIF…": "GIF 다른 이름으로 저장…",
        "导出带标注动态 GIF": "주석 포함 GIF 내보내기",
        "正在合成带标注动态 GIF…": "주석 포함 GIF 합성 중…",
        "已导出带标注动态 GIF：": "주석 포함 GIF 저장됨: ",
        "✓ GIF 已收录": "✓ GIF 저장됨",
        "已收录录制的 GIF 到当前项目": "녹화한 GIF가 현재 프로젝트에 추가되었습니다",
    },
    "de-DE": {
        "暂停": "Pause",
        "播放": "Abspielen",
        "暂停或播放 GIF 以便精准对位标注": "GIF pausieren/abspielen für präzise Anmerkungen",
        "导出 GIF": "GIF exportieren",
        "另存为 GIF…": "Als GIF speichern unter…",
        "导出带标注动态 GIF": "Annotiertes GIF exportieren",
        "正在合成带标注动态 GIF…": "Annotiertes GIF wird erstellt…",
        "已导出带标注动态 GIF：": "Annotiertes GIF exportiert: ",
        "✓ GIF 已收录": "✓ GIF erfasst",
        "已收录录制的 GIF 到当前项目": "Aufgenommenes GIF zum Projekt hinzugefügt",
    },
    "fr-FR": {
        "暂停": "Pause",
        "播放": "Lire",
        "暂停或播放 GIF 以便精准对位标注": "Mettre en pause ou lire le GIF pour aligner les annotations",
        "导出 GIF": "Exporter GIF",
        "另存为 GIF…": "Enregistrer sous GIF…",
        "导出带标注动态 GIF": "Exporter le GIF annoté",
        "正在合成带标注动态 GIF…": "Composition du GIF annoté…",
        "已导出带标注动态 GIF：": "GIF annoté exporté : ",
        "✓ GIF 已收录": "✓ GIF ajouté",
        "已收录录制的 GIF 到当前项目": "GIF enregistré ajouté au projet actuel",
    },
    "es-ES": {
        "暂停": "Pausar",
        "播放": "Reproducir",
        "暂停或播放 GIF 以便精准对位标注": "Pausar o reproducir el GIF para alinear anotaciones",
        "导出 GIF": "Exportar GIF",
        "另存为 GIF…": "Guardar como GIF…",
        "导出带标注动态 GIF": "Exportar GIF anotado",
        "正在合成带标注动态 GIF…": "Componiendo GIF anotado…",
        "已导出带标注动态 GIF：": "GIF anotado exportado: ",
        "✓ GIF 已收录": "✓ GIF guardado",
        "已收录录制的 GIF 到当前项目": "GIF grabado añadido al proyecto actual",
    },
    "pt-BR": {
        "暂停": "Pausar",
        "播放": "Reproduzir",
        "暂停或播放 GIF 以便精准对位标注": "Pausar ou reproduzir o GIF para alinhar anotações",
        "导出 GIF": "Exportar GIF",
        "另存为 GIF…": "Salvar como GIF…",
        "导出带标注动态 GIF": "Exportar GIF anotado",
        "正在合成带标注动态 GIF…": "Compondo GIF anotado…",
        "已导出带标注动态 GIF：": "GIF anotado exportado: ",
        "✓ GIF 已收录": "✓ GIF salvo",
        "已收录录制的 GIF 到当前项目": "GIF gravado adicionado ao projeto atual",
    },
    "ru-RU": {
        "暂停": "Пауза",
        "播放": "Воспр.",
        "暂停或播放 GIF 以便精准对位标注": "Пауза/воспроизведение GIF для точной разметки",
        "导出 GIF": "Экспорт GIF",
        "另存为 GIF…": "Сохранить как GIF…",
        "导出带标注动态 GIF": "Экспортировать GIF с разметкой",
        "正在合成带标注动态 GIF…": "Сборка GIF с разметкой…",
        "已导出带标注动态 GIF：": "GIF с разметкой сохранён: ",
        "✓ GIF 已收录": "✓ GIF добавлен",
        "已收录录制的 GIF 到当前项目": "Записанный GIF добавлен в текущий проект",
    },
    "it-IT": {
        "暂停": "Pausa",
        "播放": "Riproduci",
        "暂停或播放 GIF 以便精准对位标注": "Metti in pausa o riproduci la GIF per allineare le annotazioni",
        "导出 GIF": "Esporta GIF",
        "另存为 GIF…": "Salva come GIF…",
        "导出带标注动态 GIF": "Esporta GIF annotata",
        "正在合成带标注动态 GIF…": "Creazione GIF annotata…",
        "已导出带标注动态 GIF：": "GIF annotata esportata: ",
        "✓ GIF 已收录": "✓ GIF salvata",
        "已收录录制的 GIF 到当前项目": "GIF registrata aggiunta al progetto attuale",
    },
    "ar-SA": {
        "暂停": "إيقاف مؤقت",
        "播放": "تشغيل",
        "暂停或播放 GIF 以便精准对位标注": "إيقاف أو تشغيل GIF لضبط موضع الشروحات بدقة",
        "导出 GIF": "تصدير GIF",
        "另存为 GIF…": "حفظ كـ GIF باسم…",
        "导出带标注动态 GIF": "تصدير GIF مع الشروحات",
        "正在合成带标注动态 GIF…": "جارٍ دمج GIF مع الشروحات…",
        "已导出带标注动态 GIF：": "تم تصدير GIF مع الشروحات: ",
        "✓ GIF 已收录": "✓ تم حفظ GIF",
        "已收录录制的 GIF 到当前项目": "تمت إضافة GIF المسجل إلى المشروع الحالي",
    },
}

ORB_SILENT_PATTERNS = {
    "en-US": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 frames"}],
    "zh-TW": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 張 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 幀"}],
    "ja-JP": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 枚 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 コマ"}],
    "ko-KR": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1장 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1프레임"}],
    "de-DE": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 Bilder"}],
    "fr-FR": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 vues"}],
    "es-ES": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 capt."}],
    "pt-BR": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 quadros"}],
    "ru-RU": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 кадр."}],
    "it-IT": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 fotogr."}],
    "ar-SA": [{"re": r"^\+(\d+) 张 · (.+)$", "out": "+$1 · $2"}, {"re": r"^(\d+) 帧$", "out": "$1 لقطة"}],
}

for code, meta, data in PACKS:
    phrases = dict(data.get("phrases", {}))
    patterns = list(data.get("patterns", []))
    if code in SWITCH_LANG_LABEL:
        phrases["切换语言"] = SWITCH_LANG_LABEL[code]
    if code in UPDATE_PHRASES:
        phrases.update(UPDATE_PHRASES[code])
    if code in PEN_PHRASES:
        phrases.update(PEN_PHRASES[code])
    if code in PROJ_MENU_PHRASES:
        phrases.update(PROJ_MENU_PHRASES[code])
    if code in TABLE_RESIZE_PHRASES:
        phrases.update(TABLE_RESIZE_PHRASES[code])
    if code in BLANK_PAGE_PHRASES:
        phrases.update(BLANK_PAGE_PHRASES[code])
    if code in BOARD_PAN_PHRASES:
        phrases.update(BOARD_PAN_PHRASES[code])
    if code in EXPORT_MENU_PHRASES:
        phrases.update(EXPORT_MENU_PHRASES[code])
    if code in FOCUS_MARQUEE_PHRASES:
        phrases.update(FOCUS_MARQUEE_PHRASES[code])
    if code in ORB_SILENT_PHRASES:
        phrases.update(ORB_SILENT_PHRASES[code])
    if code in FOCUS_COPY_CTX_PHRASES:
        phrases.update(FOCUS_COPY_CTX_PHRASES[code])
    if code in GIF_ANNOTATE_PHRASES:
        phrases.update(GIF_ANNOTATE_PHRASES[code])
    if code in ORB_SILENT_PATTERNS:
        patterns.extend(ORB_SILENT_PATTERNS[code])
    if code in UPDATE_PATTERNS:
        patterns.append(UPDATE_PATTERNS[code])
    if code in BLANK_PAGE_PATTERNS:
        patterns.extend(BLANK_PAGE_PATTERNS[code])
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
