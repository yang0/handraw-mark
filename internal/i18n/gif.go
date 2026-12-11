package i18n

type GIFStrings struct {
	Record   string `json:"record"`
	Select   string `json:"select"`
	Start    string `json:"start"`
	Stop     string `json:"stop"`
	Cancel   string `json:"cancel"`
	Encoding string `json:"encoding"`
	Save     string `json:"save"`
	Saved    string `json:"saved"`
	OpenDir  string `json:"openDir"`
	SaveAs   string `json:"saveAs"`
	DragTip  string `json:"dragTip"`
	Failed   string `json:"failed"`
}

var gifCatalog = map[string]GIFStrings{
	"en-US": {"Record GIF", "Drag to select an area or click a window. Esc to cancel.", "Start recording", "Stop", "Cancel", "Encoding GIF…", "Save GIF", "GIF Saved", "Open Folder", "Save As…", "Drag to move", "Could not record or save the GIF"},
	"zh-CN": {"录制 GIF", "拖拽框选区域或单击吸附窗口，按 Esc 取消", "开始录制", "停止", "取消", "正在生成 GIF…", "保存 GIF", "GIF 已保存", "打开目录", "另存为", "按住拖动控制条", "GIF 录制或保存失败"},
	"zh-TW": {"錄製 GIF", "拖曳框選區域或點選視窗，按 Esc 取消", "開始錄製", "停止", "取消", "正在產生 GIF…", "儲存 GIF", "GIF 已儲存", "開啟目錄", "另存新檔", "按住拖曳控制列", "GIF 錄製或儲存失敗"},
	"ja-JP": {"GIF を録画", "ドラッグで範囲を選択、またはウィンドウをクリック。Esc でキャンセル。", "録画開始", "停止", "キャンセル", "GIF を生成中…", "GIF を保存", "GIF を保存しました", "フォルダを開く", "別名保存", "ドラッグして移動", "GIF の録画または保存に失敗しました"},
	"ko-KR": {"GIF 녹화", "영역을 드래그하거나 창을 클릭하세요. Esc로 취소.", "녹화 시작", "중지", "취소", "GIF 생성 중…", "GIF 저장", "GIF 저장됨", "폴더 열기", "다른 이름 저장", "드래그하여 이동", "GIF를 녹화하거나 저장하지 못했습니다"},
	"de-DE": {"GIF aufnehmen", "Bereich ziehen oder Fenster anklicken. Esc zum Abbrechen.", "Aufnahme starten", "Stopp", "Abbrechen", "GIF wird erstellt…", "GIF speichern", "GIF gespeichert", "Ordner öffnen", "Speichern unter", "Zum Verschieben ziehen", "GIF konnte nicht aufgenommen oder gespeichert werden"},
	"fr-FR": {"Enregistrer un GIF", "Tracez une zone ou cliquez sur une fenêtre. Échap pour annuler.", "Démarrer", "Arrêter", "Annuler", "Création du GIF…", "Enregistrer le GIF", "GIF enregistré", "Ouvrir dossier", "Enregistrer sous", "Glisser pour déplacer", "Impossible de capturer ou d’enregistrer le GIF"},
	"es-ES": {"Grabar GIF", "Arrastra para seleccionar un área o haz clic en una ventana. Esc para cancelar.", "Iniciar grabación", "Detener", "Cancelar", "Generando GIF…", "Guardar GIF", "GIF guardado", "Abrir carpeta", "Guardar como", "Arrastra para mover", "No se pudo grabar o guardar el GIF"},
	"pt-BR": {"Gravar GIF", "Arraste para selecionar uma área ou clique em uma janela. Esc para cancelar.", "Iniciar gravação", "Parar", "Cancelar", "Gerando GIF…", "Salvar GIF", "GIF salvo", "Abrir pasta", "Salvar como", "Arraste para mover", "Não foi possível gravar ou salvar o GIF"},
	"ru-RU": {"Записать GIF", "Выделите область или щёлкните окно. Esc для отмены.", "Начать запись", "Стоп", "Отмена", "Создание GIF…", "Сохранить GIF", "GIF сохранён", "Открыть папку", "Сохранить как", "Перетащите", "Не удалось записать или сохранить GIF"},
	"it-IT": {"Registra GIF", "Trascina per selezionare un’area o fai clic su una finestra. Esc per annullare.", "Avvia registrazione", "Ferma", "Annulla", "Creazione GIF…", "Salva GIF", "GIF salvata", "Apri cartella", "Salva con nome", "Trascina per spostare", "Impossibile registrare o salvare la GIF"},
	"ar-SA": {"تسجيل GIF", "اسحب لتحديد منطقة أو انقر على نافذة. اضغط Esc للإلغاء.", "بدء التسجيل", "إيقاف", "إلغاء", "جارٍ إنشاء GIF…", "حفظ GIF", "تم حفظ GIF", "فتح المجلد", "حفظ باسم", "اسحب للتحريك", "تعذّر تسجيل GIF أو حفظه"},
}

func GIF(lang string) GIFStrings { return gifCatalog[Normalize(lang)] }
