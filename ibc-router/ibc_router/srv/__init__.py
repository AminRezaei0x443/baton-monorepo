from ibc_router.srv.routers import router
from ibc_router.srv.tasks.lifespan import lifespan
from fastapi import FastAPI

app = FastAPI(lifespan=lifespan)
app.include_router(router)
