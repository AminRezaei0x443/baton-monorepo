from contextlib import asynccontextmanager
from fastapi import FastAPI

lifespan_handler = None


def set_lifespan(fn):
    global lifespan_handler
    lifespan_handler = fn


@asynccontextmanager
async def lifespan(app: FastAPI):
    if lifespan_handler is not None:
        lifespan_handler(app)
    yield
