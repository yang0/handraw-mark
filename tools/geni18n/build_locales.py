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

for code, meta, data in PACKS:
    phrases = dict(data.get("phrases", {}))
    if code in SWITCH_LANG_LABEL:
        phrases["切换语言"] = SWITCH_LANG_LABEL[code]
    payload = {
        "meta": meta,
        "ui": {},
        "phrases": phrases,
        "patterns": data.get("patterns", []),
    }
    dst = OUT_DIR / f"{code}.json"
    dst.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"Wrote {dst.name}: {len(payload['phrases'])} phrases, {len(payload['patterns'])} patterns")

# Audit en-US against extracted HTML texts and HTML attrs
ext_path = Path(r"C:\Users\yang0\.gemini\antigravity\brain\ea70482e-fd8b-4bed-9ac1-d5612ea7aa79\scratch\extracted_strings.json")
if ext_path.exists():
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
