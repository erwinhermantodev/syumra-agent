# gateway/router.py — Gateway Layer for Community Agent
# Receives HTTP requests, validates input, delegates to agents.
# No business logic here — only routing and request/response formatting.
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from community.agents.caption import generate_caption
from community.agents.tips import generate_tips
from community.agents.faq import generate_faq

app = FastAPI(
    title="Syumra Community Agent",
    description="Agent 4 — LLM-powered community content generation",
    version="2.0.0",
)


class CaptionRequest(BaseModel):
    topic: str = "umrah"


class FAQRequest(BaseModel):
    question: str


@app.post("/caption")
async def caption(req: CaptionRequest):
    """Agent Layer: Generate IG carousel caption with viral hooks."""
    if not req.topic.strip():
        raise HTTPException(status_code=400, detail="topic is required")
    result = generate_caption(req.topic)
    return {"result": result}


@app.post("/tips")
async def tips():
    """Agent Layer: Generate daily Umrah tip."""
    result = generate_tips()
    return {"result": result}


@app.post("/faq")
async def faq(req: FAQRequest):
    """Agent Layer: Answer an Umrah FAQ."""
    if not req.question.strip():
        raise HTTPException(status_code=400, detail="question is required")
    result = generate_faq(req.question)
    return {"result": result}


# Also handle posting endpoints proxied from the Go gateway
@app.post("/post/instagram")
async def post_ig(req: CaptionRequest):
    """Proxy: IG posting is handled by Go gateway, but caption generation lives here."""
    result = generate_caption(req.topic)
    return {"result": f"✅ Caption ready for IG post:\n\n{result}"}


@app.post("/post/tiktok")
async def post_tt(req: CaptionRequest):
    result = generate_caption(req.topic)
    return {"result": f"📱 TikTok caption ready:\n\n{result}\n\n⚠️ Upload video manually at https://www.tiktok.com/upload"}


@app.get("/health")
async def health():
    return {"status": "ok", "agent": "community", "version": "2.0.0"}
