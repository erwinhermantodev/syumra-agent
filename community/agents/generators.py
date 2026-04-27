from .ollama_client import ollama_generate, load_prompt, PERSONA


def generate_caption(topic: str) -> str:
    template = load_prompt("caption")
    prompt = template.replace("{topic}", topic)
    return ollama_generate(prompt, system=PERSONA)


def generate_tips() -> str:
    prompt = load_prompt("tips")
    return ollama_generate(prompt, system=PERSONA)


def generate_dm(tier: str, username: str) -> str:
    template = load_prompt("dm")
    prompt = (
        f"Gunakan template DM tier {tier.upper()} dari teks berikut:\n\n{template}\n\n"
        f"Buat DM untuk username: @{username}\n"
        f"Ganti {{username}} dengan {username} dan {{tier}} dengan {tier}."
    )
    return ollama_generate(prompt, system=PERSONA)


def generate_faq(question: str) -> str:
    prompt = (
        f"Jawab pertanyaan berikut tentang Umrah dalam Bahasa Indonesia yang informatif dan islami:\n\n"
        f"Pertanyaan: {question}\n\n"
        f"Sertakan referensi singkat dari Al-Quran atau Hadits jika relevan. "
        f"Sebutkan fitur Syumra yang bisa membantu di akhir jawaban."
    )
    return ollama_generate(prompt, system=PERSONA)
