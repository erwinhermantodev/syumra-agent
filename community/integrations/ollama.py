# integrations/ollama.py — Integration Layer
# Wraps all Ollama LLM API calls. No business logic here.
import os
import httpx

OLLAMA_BASE_URL = os.getenv("OLLAMA_BASE_URL", "http://ollama:11434")
OLLAMA_MODEL = os.getenv("OLLAMA_MODEL", "llama3")

SYUMRA_PERSONA = """Kamu adalah asisten konten digital Syumra — aplikasi panduan Umrah terpercaya untuk jamaah Indonesia.
Gaya bahasa: hangat, islami, informatif, Bahasa Indonesia conversational.
Target audiens: Muslim Indonesia usia 25-55 tahun yang akan atau sudah umrah."""


def generate(prompt: str, system: str = SYUMRA_PERSONA) -> str:
    """Send a prompt to Ollama and return the response text."""
    payload = {
        "model": OLLAMA_MODEL,
        "prompt": prompt,
        "system": system,
        "stream": False,
    }
    try:
        resp = httpx.post(
            f"{OLLAMA_BASE_URL}/api/generate",
            json=payload,
            timeout=120.0,
        )
        resp.raise_for_status()
        data = resp.json()
        # Surface Ollama-level errors immediately (e.g. model not found)
        if "error" in data:
            return f"❌ Ollama: {data['error']}"
        return data.get("response", "").strip()
    except httpx.TimeoutException:
        return "⚠️ Ollama timeout — model is loading. Try again in 30s."
    except Exception as e:
        return f"❌ Ollama error: {e}"
