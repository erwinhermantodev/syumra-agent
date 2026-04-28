# agents/caption.py — Agent Layer: caption generation use-case
from community.integrations.ollama import generate


CAPTION_TEMPLATE = """Buat caption Instagram carousel untuk konten Umrah tentang: {topic}

Gunakan viral hook formula (pilih yang paling cocok):
1. Curiosity gap: "Hal yang JARANG diketahui jamaah umrah tentang {topic}..."
2. Fear + Relief: "Kesalahan umum saat {topic} — dan cara menghindarinya"
3. Listicle: "5 tips {topic} wajib kamu tahu sebelum berangkat"

Struktur:
- Hook kuat (1-2 kalimat)
- 3-5 poin penting (pakai emoji)
- CTA: download Syumra atau simpan post ini
- 15-20 hashtag: #umrah #umroh #jamaahumbrah #syumra #panduan_umroh dll

Bahasa Indonesia conversational dan engaging."""


def generate_caption(topic: str) -> str:
    """Generate an IG carousel caption using viral hook formulas."""
    prompt = CAPTION_TEMPLATE.format(topic=topic)
    return generate(prompt)
