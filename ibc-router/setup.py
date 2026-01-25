from setuptools import find_packages, setup

setup(
    name="py-ibc-router",
    version="0.0.1",
    description="Cross-chain IBC Router",
    license="MIT",
    packages=find_packages(exclude=["test"]),
    author="Amin Rezaei",
    author_email="AminRezaei0x443@gmail.com",
    keywords=[],
    entry_points={
        "console_scripts": [
            "ibc-router=ibc_router.main:main",
        ],
    },
    url="https://github.com/AminRezaei0x443/baton-monorepo",
    install_requires=[],
    extras_require={},
)
