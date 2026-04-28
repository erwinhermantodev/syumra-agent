# agents/tips.py — Agent Layer: daily Umrah tip generation
from community.integrations.ollama import generate

TIPS_PROMPT = """Buat 1 tips Umrah harian dalam Bahasa Indonesia yang inspiring dan praktis.

Format wajib:
💡 *Tips Umrah Hari Ini*

[Judul tips yang menarik]

[Penjelasan 2-3 kalimat, praktis dan mudah dipahami]

📖 [Ayat atau hadits pendek yang relevan + terjemahan]

📱 Download Syumra untuk panduan Umrah lengkap di genggamanmu.

#syumra #tipsumrah #umrah #panduan_umroh #jamaahumbrah

Pilih topik acak dari: niat ihram, tawaf, sa'i, tahalul, ziarah Madinah,
adab Masjidil Haram, doa umrah, persiapan fisik, perlengkapan umrah, tips hemat di tanah suci."""


def generate_tips() -> str:
    """Generate one daily Umrah tip in Indonesian."""
    return generate(TIPS_PROMPT)
