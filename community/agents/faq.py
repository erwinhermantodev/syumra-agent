# agents/faq.py — Agent Layer: Umrah FAQ answering use-case
from community.integrations.ollama import generate


def generate_faq(question: str) -> str:
    """Answer an Umrah FAQ in Indonesian with Islamic references."""
    prompt = f"""Jawab pertanyaan berikut tentang Umrah dalam Bahasa Indonesia yang informatif dan islami:

Pertanyaan: {question}

Format jawaban:
- Jawaban langsung dan jelas (2-3 paragraf)
- Sertakan referensi singkat Al-Quran atau Hadits jika relevan
- Sebutkan fitur Syumra yang bisa membantu di akhir jawaban
- Tutup dengan doa singkat

Gaya bahasa: hangat seperti ustadz muda yang akrab, tidak menggurui."""
    return generate(prompt)
