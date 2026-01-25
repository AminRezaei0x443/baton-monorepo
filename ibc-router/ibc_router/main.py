from fastapi import FastAPI
import uvicorn
from ibc_router.app.config import Config
from ibc_router.logic.updater import update_all_chain_states
from ibc_router.srv import app
from ibc_router.db.mongo import Database
from ibc_router.srv.tasks.lifespan import set_lifespan
import asyncio


def lifespan(app: FastAPI):
    if Config.update_allowed():
        asyncio.create_task(update_all_chain_states())


def main():
    Config.load()
    Database.connect()
    set_lifespan(lifespan)
    uvicorn.run(app, host="0.0.0.0", port=Config.port(), log_level="info")


if __name__ == "__main__":
    main()
