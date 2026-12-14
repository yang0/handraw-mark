package i18n

import "strings"

const DefaultLang = "en-US"

// Supported lists all 12 supported BCP-47 locale codes in display order.
var Supported = []string{
	"en-US",
	"zh-CN",
	"zh-TW",
	"ja-JP",
	"ko-KR",
	"de-DE",
	"fr-FR",
	"es-ES",
	"pt-BR",
	"ru-RU",
	"it-IT",
	"ar-SA",
}

// Normalize maps any locale string to a supported code, defaulting to en-US.
func Normalize(lang string) string {
	s := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(lang, "_", "-")))
	switch {
	case s == "" || strings.HasPrefix(s, "en"):
		return "en-US"
	case s == "zh-tw" || s == "zh-hk" || s == "zh-hant":
		return "zh-TW"
	case strings.HasPrefix(s, "zh"):
		return "zh-CN"
	case strings.HasPrefix(s, "ja"):
		return "ja-JP"
	case strings.HasPrefix(s, "ko"):
		return "ko-KR"
	case strings.HasPrefix(s, "de"):
		return "de-DE"
	case strings.HasPrefix(s, "fr"):
		return "fr-FR"
	case strings.HasPrefix(s, "es"):
		return "es-ES"
	case strings.HasPrefix(s, "pt"):
		return "pt-BR"
	case strings.HasPrefix(s, "ru"):
		return "ru-RU"
	case strings.HasPrefix(s, "it"):
		return "it-IT"
	case strings.HasPrefix(s, "ar"):
		return "ar-SA"
	default:
		return DefaultLang
	}
}

// NativeStrings holds OS-level desktop strings (window title, tray menu, Win32 orb menu, system dialogs).
type NativeStrings struct {
	AppName               string
	DefaultProjectName    string
	TrayOpenBoard         string
	TraySnip              string
	TrayPasteClipboard    string
	TrayScrollCapture     string
	TrayToggleOrb         string
	TrayOpenLogs          string
	TrayQuit              string
	OrbSnip               string
	OrbPasteClipboard     string
	OrbScrollCapture      string
	OrbOpenBoard          string
	OrbHideOrb            string
	OrbQuit               string
	DialogOpenImageTitle  string
	DialogOpenImageFilter string
	DialogOpenProjTitle   string
	DialogOpenProjFilter  string
	DialogPickDirTitle    string
	DialogSavePNGTitle    string
	DialogSavePNGFilter   string
	ClipboardEmpty        string
	ClipboardReadFailed   string
	ClipboardTitlePrefix  string
}

var catalogs = map[string]NativeStrings{
	"en-US": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "My Project",
		TrayOpenBoard:         "Open Infinite Board",
		TraySnip:              "Snip Region / Window",
		TrayPasteClipboard:    "Paste Image from Clipboard",
		TrayScrollCapture:     "Scrolling Window Capture",
		TrayToggleOrb:         "Show / Hide Floating Bar",
		TrayOpenLogs:          "Open Diagnostic Logs",
		TrayQuit:              "Quit Handraw Mark",
		OrbSnip:               "Snip Region / Window\tAlt+Shift+A",
		OrbPasteClipboard:     "Paste from Clipboard\tAlt+Shift+W",
		OrbScrollCapture:      "Scrolling Capture\tAlt+Shift+F",
		OrbOpenBoard:          "Open Infinite Board",
		OrbHideOrb:            "Hide Floating Bar\tAlt+Shift+B",
		OrbQuit:               "Quit Handraw Mark",
		DialogOpenImageTitle:  "Open Image or Project",
		DialogOpenImageFilter: "Images & Projects (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Open Saved Project (project.hmark.json)",
		DialogOpenProjFilter:  "Handraw Mark Project (project.hmark.json)",
		DialogPickDirTitle:    "Choose Project Folder",
		DialogSavePNGTitle:    "Save Annotated PNG",
		DialogSavePNGFilter:   "PNG Image (*.png)",
		ClipboardEmpty:        "No image found in clipboard",
		ClipboardReadFailed:   "Failed to read clipboard",
		ClipboardTitlePrefix:  "Clipboard ",
	},
	"zh-CN": {
		AppName:               "手绘图注",
		DefaultProjectName:    "默认项目",
		TrayOpenBoard:         "打开项目画布",
		TraySnip:              "区域 / 窗口吸附截屏",
		TrayPasteClipboard:    "剪贴板贴图入库",
		TrayScrollCapture:     "当前窗口滚动截长图",
		TrayToggleOrb:         "显示 / 隐藏桌面悬浮球",
		TrayOpenLogs:          "查看运行日志（问题反馈）",
		TrayQuit:              "退出 手绘图注",
		OrbSnip:               "区域 / 窗口吸附截屏\tAlt+Shift+A",
		OrbPasteClipboard:     "剪贴板贴图入库\tAlt+Shift+W",
		OrbScrollCapture:      "当前窗口滚动截长图\tAlt+Shift+F",
		OrbOpenBoard:          "打开项目无限画布",
		OrbHideOrb:            "隐藏悬浮球\tAlt+Shift+B",
		OrbQuit:               "退出 手绘图注",
		DialogOpenImageTitle:  "打开截图、手绘标注图或项目清单",
		DialogOpenImageFilter: "图片与项目 (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "打开之前保存的项目文件 (project.hmark.json)",
		DialogOpenProjFilter:  "handraw-mark 项目文件 (project.hmark.json)",
		DialogPickDirTitle:    "选择或新建项目文件夹",
		DialogSavePNGTitle:    "导出手绘标注 PNG",
		DialogSavePNGFilter:   "PNG 图片 (*.png)",
		ClipboardEmpty:        "剪贴板里当前没有图片",
		ClipboardReadFailed:   "读取剪贴板失败",
		ClipboardTitlePrefix:  "剪贴板贴图 ",
	},
	"zh-TW": {
		AppName:               "手繪圖註",
		DefaultProjectName:    "預設專案",
		TrayOpenBoard:         "開啟專案畫布",
		TraySnip:              "區域 / 視窗吸附截圖",
		TrayPasteClipboard:    "剪貼簿貼圖匯入",
		TrayScrollCapture:     "視窗捲動長截圖",
		TrayToggleOrb:         "顯示 / 隱藏懸浮工具列",
		TrayOpenLogs:          "檢視執行日誌（問題回報）",
		TrayQuit:              "結束 手繪圖註",
		OrbSnip:               "區域 / 視窗吸附截圖\tAlt+Shift+A",
		OrbPasteClipboard:     "剪貼簿貼圖匯入\tAlt+Shift+W",
		OrbScrollCapture:      "視窗捲動長截圖\tAlt+Shift+F",
		OrbOpenBoard:          "開啟無限畫布",
		OrbHideOrb:            "隱藏懸浮工具列\tAlt+Shift+B",
		OrbQuit:               "結束 手繪圖註",
		DialogOpenImageTitle:  "開啟圖片或專案檔案",
		DialogOpenImageFilter: "圖片與專案 (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "開啟已儲存的專案 (project.hmark.json)",
		DialogOpenProjFilter:  "Handraw Mark 專案檔 (project.hmark.json)",
		DialogPickDirTitle:    "選擇專案資料夾",
		DialogSavePNGTitle:    "儲存標註 PNG 圖片",
		DialogSavePNGFilter:   "PNG 圖片 (*.png)",
		ClipboardEmpty:        "剪貼簿中目前沒有圖片",
		ClipboardReadFailed:   "讀取剪貼簿失敗",
		ClipboardTitlePrefix:  "剪貼簿圖片 ",
	},
	"ja-JP": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "マイプロジェクト",
		TrayOpenBoard:         "無限ボードを開く",
		TraySnip:              "範囲・ウィンドウキャプチャ",
		TrayPasteClipboard:    "クリップボードから画像を追加",
		TrayScrollCapture:     "スクロール長尺キャプチャ",
		TrayToggleOrb:         "フローティングバーを表示 / 非表示",
		TrayOpenLogs:          "診断ログを開く",
		TrayQuit:              "Handraw Mark を終了",
		OrbSnip:               "範囲・ウィンドウキャプチャ\tAlt+Shift+A",
		OrbPasteClipboard:     "クリップボードから追加\tAlt+Shift+W",
		OrbScrollCapture:      "スクロールキャプチャ\tAlt+Shift+F",
		OrbOpenBoard:          "無限ボードを開く",
		OrbHideOrb:            "フローティングバーを隠す\tAlt+Shift+B",
		OrbQuit:               "Handraw Mark を終了",
		DialogOpenImageTitle:  "画像またはプロジェクトを開く",
		DialogOpenImageFilter: "画像とプロジェクト (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "保存済みプロジェクトを開く (project.hmark.json)",
		DialogOpenProjFilter:  "Handraw Mark プロジェクト (project.hmark.json)",
		DialogPickDirTitle:    "プロジェクトフォルダを選択",
		DialogSavePNGTitle:    "注釈付き PNG を保存",
		DialogSavePNGFilter:   "PNG 画像 (*.png)",
		ClipboardEmpty:        "クリップボードに画像がありません",
		ClipboardReadFailed:   "クリップボードの読み取りに失敗しました",
		ClipboardTitlePrefix:  "クリップボード ",
	},
	"ko-KR": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "내 프로젝트",
		TrayOpenBoard:         "무한 보드 열기",
		TraySnip:              "영역 / 창 캡처",
		TrayPasteClipboard:    "클립보드 이미지 붙여넣기",
		TrayScrollCapture:     "스크롤 전체 캡처",
		TrayToggleOrb:         "플로팅 바 표시 / 숨기기",
		TrayOpenLogs:          "진단 로그 열기",
		TrayQuit:              "Handraw Mark 종료",
		OrbSnip:               "영역 / 창 캡처\tAlt+Shift+A",
		OrbPasteClipboard:     "클립보드 이미지 추가\tAlt+Shift+W",
		OrbScrollCapture:      "스크롤 캡처\tAlt+Shift+F",
		OrbOpenBoard:          "무한 보드 열기",
		OrbHideOrb:            "플로팅 바 숨기기\tAlt+Shift+B",
		OrbQuit:               "Handraw Mark 종료",
		DialogOpenImageTitle:  "이미지 또는 프로젝트 열기",
		DialogOpenImageFilter: "이미지 및 프로젝트 (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "저장된 프로젝트 열기 (project.hmark.json)",
		DialogOpenProjFilter:  "Handraw Mark 프로젝트 (project.hmark.json)",
		DialogPickDirTitle:    "프로젝트 폴더 선택",
		DialogSavePNGTitle:    "주석 PNG 저장",
		DialogSavePNGFilter:   "PNG 이미지 (*.png)",
		ClipboardEmpty:        "클립보드에 이미지가 없습니다",
		ClipboardReadFailed:   "클립보드 읽기에 실패했습니다",
		ClipboardTitlePrefix:  "클립보드 ",
	},
	"de-DE": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "Mein Projekt",
		TrayOpenBoard:         "Board öffnen",
		TraySnip:              "Bereich / Fenster aufnehmen",
		TrayPasteClipboard:    "Bild aus Zwischenablage",
		TrayScrollCapture:     "Scroll-Aufnahme",
		TrayToggleOrb:         "Schwebende Leiste ein-/ausblenden",
		TrayOpenLogs:          "Diagnoseprotokolle öffnen",
		TrayQuit:              "Handraw Mark beenden",
		OrbSnip:               "Bereich / Fenster aufnehmen\tAlt+Shift+A",
		OrbPasteClipboard:     "Aus Zwischenablage einfügen\tAlt+Shift+W",
		OrbScrollCapture:      "Scroll-Aufnahme\tAlt+Shift+F",
		OrbOpenBoard:          "Board öffnen",
		OrbHideOrb:            "Schwebende Leiste ausblenden\tAlt+Shift+B",
		OrbQuit:               "Handraw Mark beenden",
		DialogOpenImageTitle:  "Bild oder Projekt öffnen",
		DialogOpenImageFilter: "Bilder & Projekte (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Gespeichertes Projekt öffnen (project.hmark.json)",
		DialogOpenProjFilter:  "Handraw Mark-Projekt (project.hmark.json)",
		DialogPickDirTitle:    "Projektordner auswählen",
		DialogSavePNGTitle:    "Kommentiertes PNG speichern",
		DialogSavePNGFilter:   "PNG-Bild (*.png)",
		ClipboardEmpty:        "Kein Bild in der Zwischenablage",
		ClipboardReadFailed:   "Zwischenablage konnte nicht gelesen werden",
		ClipboardTitlePrefix:  "Zwischenablage ",
	},
	"fr-FR": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "Mon projet",
		TrayOpenBoard:         "Ouvrir le tableau",
		TraySnip:              "Capturer une zone / fenêtre",
		TrayPasteClipboard:    "Coller depuis le presse-papiers",
		TrayScrollCapture:     "Capture défilante",
		TrayToggleOrb:         "Afficher / Masquer la barre flottante",
		TrayOpenLogs:          "Ouvrir les journaux de diagnostic",
		TrayQuit:              "Quitter Handraw Mark",
		OrbSnip:               "Capturer zone / fenêtre\tAlt+Shift+A",
		OrbPasteClipboard:     "Coller du presse-papiers\tAlt+Shift+W",
		OrbScrollCapture:      "Capture défilante\tAlt+Shift+F",
		OrbOpenBoard:          "Ouvrir le tableau",
		OrbHideOrb:            "Masquer la barre flottante\tAlt+Shift+B",
		OrbQuit:               "Quitter Handraw Mark",
		DialogOpenImageTitle:  "Ouvrir une image ou un projet",
		DialogOpenImageFilter: "Images et projets (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Ouvrir un projet enregistré (project.hmark.json)",
		DialogOpenProjFilter:  "Projet Handraw Mark (project.hmark.json)",
		DialogPickDirTitle:    "Choisir un dossier de projet",
		DialogSavePNGTitle:    "Enregistrer le PNG annoté",
		DialogSavePNGFilter:   "Image PNG (*.png)",
		ClipboardEmpty:        "Aucune image dans le presse-papiers",
		ClipboardReadFailed:   "Impossible de lire le presse-papiers",
		ClipboardTitlePrefix:  "Presse-papiers ",
	},
	"es-ES": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "Mi proyecto",
		TrayOpenBoard:         "Abrir pizarra",
		TraySnip:              "Capturar área / ventana",
		TrayPasteClipboard:    "Pegar imagen del portapapeles",
		TrayScrollCapture:     "Captura con desplazamiento",
		TrayToggleOrb:         "Mostrar / Ocultar barra flotante",
		TrayOpenLogs:          "Abrir registros de diagnóstico",
		TrayQuit:              "Salir de Handraw Mark",
		OrbSnip:               "Capturar área / ventana\tAlt+Shift+A",
		OrbPasteClipboard:     "Pegar del portapapeles\tAlt+Shift+W",
		OrbScrollCapture:      "Captura larga\tAlt+Shift+F",
		OrbOpenBoard:          "Abrir pizarra",
		OrbHideOrb:            "Ocultar barra flotante\tAlt+Shift+B",
		OrbQuit:               "Salir de Handraw Mark",
		DialogOpenImageTitle:  "Abrir imagen o proyecto",
		DialogOpenImageFilter: "Imágenes y proyectos (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Abrir proyecto guardado (project.hmark.json)",
		DialogOpenProjFilter:  "Proyecto Handraw Mark (project.hmark.json)",
		DialogPickDirTitle:    "Elegir carpeta del proyecto",
		DialogSavePNGTitle:    "Guardar PNG anotado",
		DialogSavePNGFilter:   "Imagen PNG (*.png)",
		ClipboardEmpty:        "No hay ninguna imagen en el portapapeles",
		ClipboardReadFailed:   "No se pudo leer el portapapeles",
		ClipboardTitlePrefix:  "Portapapeles ",
	},
	"pt-BR": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "Meu Projeto",
		TrayOpenBoard:         "Abrir quadro",
		TraySnip:              "Capturar área / janela",
		TrayPasteClipboard:    "Colar imagem da área de transferência",
		TrayScrollCapture:     "Captura com rolagem",
		TrayToggleOrb:         "Mostrar / Ocultar barra flutuante",
		TrayOpenLogs:          "Abrir logs de diagnóstico",
		TrayQuit:              "Sair do Handraw Mark",
		OrbSnip:               "Capturar área / janela\tAlt+Shift+A",
		OrbPasteClipboard:     "Colar da área de transferência\tAlt+Shift+W",
		OrbScrollCapture:      "Captura longa\tAlt+Shift+F",
		OrbOpenBoard:          "Abrir quadro",
		OrbHideOrb:            "Ocultar barra flutuante\tAlt+Shift+B",
		OrbQuit:               "Sair do Handraw Mark",
		DialogOpenImageTitle:  "Abrir imagem ou projeto",
		DialogOpenImageFilter: "Imagens e projetos (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Abrir projeto salvo (project.hmark.json)",
		DialogOpenProjFilter:  "Projeto Handraw Mark (project.hmark.json)",
		DialogPickDirTitle:    "Escolher pasta do projeto",
		DialogSavePNGTitle:    "Salvar PNG anotado",
		DialogSavePNGFilter:   "Imagem PNG (*.png)",
		ClipboardEmpty:        "Nenhuma imagem na área de transferência",
		ClipboardReadFailed:   "Falha ao ler a área de transferência",
		ClipboardTitlePrefix:  "Área de transferência ",
	},
	"ru-RU": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "Мой проект",
		TrayOpenBoard:         "Открыть доску",
		TraySnip:              "Снимок области / окна",
		TrayPasteClipboard:    "Вставить из буфера обмена",
		TrayScrollCapture:     "Длинный скриншот с прокруткой",
		TrayToggleOrb:         "Показать / Скрыть плавающую панель",
		TrayOpenLogs:          "Открыть журнал диагностики",
		TrayQuit:              "Выйти из Handraw Mark",
		OrbSnip:               "Снимок области / окна\tAlt+Shift+A",
		OrbPasteClipboard:     "Вставить из буфера\tAlt+Shift+W",
		OrbScrollCapture:      "Скриншот с прокруткой\tAlt+Shift+F",
		OrbOpenBoard:          "Открыть доску",
		OrbHideOrb:            "Скрыть панель\tAlt+Shift+B",
		OrbQuit:               "Выйти из Handraw Mark",
		DialogOpenImageTitle:  "Открыть изображение или проект",
		DialogOpenImageFilter: "Изображения и проекты (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Открыть сохранённый проект (project.hmark.json)",
		DialogOpenProjFilter:  "Проект Handraw Mark (project.hmark.json)",
		DialogPickDirTitle:    "Выбрать папку проекта",
		DialogSavePNGTitle:    "Сохранить PNG с аннотациями",
		DialogSavePNGFilter:   "Изображение PNG (*.png)",
		ClipboardEmpty:        "В буфере обмена нет изображения",
		ClipboardReadFailed:   "Не удалось прочитать буфер обмена",
		ClipboardTitlePrefix:  "Буфер обмена ",
	},
	"it-IT": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "Il mio progetto",
		TrayOpenBoard:         "Apri lavagna",
		TraySnip:              "Cattura area / finestra",
		TrayPasteClipboard:    "Incolla immagine dagli appunti",
		TrayScrollCapture:     "Cattura a scorrimento",
		TrayToggleOrb:         "Mostra / Nascondi barra mobile",
		TrayOpenLogs:          "Apri log di diagnostica",
		TrayQuit:              "Esci da Handraw Mark",
		OrbSnip:               "Cattura area / finestra\tAlt+Shift+A",
		OrbPasteClipboard:     "Incolla dagli appunti\tAlt+Shift+W",
		OrbScrollCapture:      "Cattura a scorrimento\tAlt+Shift+F",
		OrbOpenBoard:          "Apri lavagna",
		OrbHideOrb:            "Nascondi barra mobile\tAlt+Shift+B",
		OrbQuit:               "Esci da Handraw Mark",
		DialogOpenImageTitle:  "Apri immagine o progetto",
		DialogOpenImageFilter: "Immagini e progetti (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "Apri progetto salvato (project.hmark.json)",
		DialogOpenProjFilter:  "Progetto Handraw Mark (project.hmark.json)",
		DialogPickDirTitle:    "Scegli cartella del progetto",
		DialogSavePNGTitle:    "Salva PNG annotato",
		DialogSavePNGFilter:   "Immagine PNG (*.png)",
		ClipboardEmpty:        "Nessuna immagine negli appunti",
		ClipboardReadFailed:   "Impossibile leggere gli appunti",
		ClipboardTitlePrefix:  "Appunti ",
	},
	"ar-SA": {
		AppName:               "Handraw Mark",
		DefaultProjectName:    "مشروعي",
		TrayOpenBoard:         "فتح اللوحة اللانهائية",
		TraySnip:              "التقاط منطقة / نافذة",
		TrayPasteClipboard:    "لصق صورة من الحافظة",
		TrayScrollCapture:     "التقاط طويل بالتمرير",
		TrayToggleOrb:         "إظهار / إخفاء الشريط العائم",
		TrayOpenLogs:          "فتح سجلات التشخيص",
		TrayQuit:              "إنهاء Handraw Mark",
		OrbSnip:               "التقاط منطقة / نافذة\tAlt+Shift+A",
		OrbPasteClipboard:     "لصق من الحافظة\tAlt+Shift+W",
		OrbScrollCapture:      "التقاط بالتمرير\tAlt+Shift+F",
		OrbOpenBoard:          "فتح اللوحة اللانهائية",
		OrbHideOrb:            "إخفاء الشريط العائم\tAlt+Shift+B",
		OrbQuit:               "إنهاء Handraw Mark",
		DialogOpenImageTitle:  "فتح صورة أو مشروع",
		DialogOpenImageFilter: "الصور والمشاريع (*.png, *.jpg, *.webp, project.hmark.json)",
		DialogOpenProjTitle:   "فتح مشروع محفوظ (project.hmark.json)",
		DialogOpenProjFilter:  "مشروع Handraw Mark (project.hmark.json)",
		DialogPickDirTitle:    "اختر مجلد المشروع",
		DialogSavePNGTitle:    "حفظ صورة PNG مع الشروحات",
		DialogSavePNGFilter:   "صورة PNG (*.png)",
		ClipboardEmpty:        "لا توجد صورة في الحافظة حالياً",
		ClipboardReadFailed:   "تعذرت قراءة الحافظة",
		ClipboardTitlePrefix:  "الحافظة ",
	},
}

// Get returns the localized native string catalog for the given language code (defaults to en-US).
func Get(lang string) NativeStrings {
	code := Normalize(lang)
	if s, ok := catalogs[code]; ok {
		return s
	}
	return catalogs[DefaultLang]
}
