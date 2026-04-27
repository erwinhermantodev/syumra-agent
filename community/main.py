from fastapi import FastAPI
from pydantic import BaseModel
from agents.generators import generate_caption, generate_tips, generate_dm, generate_faq

app = FastAPI(title="Syumra Community Agent", version="1.0.0")


class CaptionRequest(BaseModel):
    topic: str = "umrah"


class DMRequest(BaseModel):
    tier: str = "nano"
    username: str = ""


class FAQRequest(BaseModel):
    question: str = ""


@app.post("/tips")
async def tips():
    result = generate_tips()
    return {"result": result}


@app.post("/caption")
async def caption(req: CaptionRequest):
    result = generate_caption(req.topic)
    return {"result": result}


@app.post("/dm")
async def dm(req: DMRequest):
    result = generate_dm(req.tier, req.username)
    return {"result": result}


@app.post("/faq")
async def faq(req: FAQRequest):
    result = generate_faq(req.question)
    return {"result": result}


@app.get("/health")
async def health():
    return {"status": "ok"}
