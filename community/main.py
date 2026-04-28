# community/main.py — Entry point for Community Agent
# Starts the FastAPI gateway router.
import uvicorn
from community.gateway.router import app

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8083)
