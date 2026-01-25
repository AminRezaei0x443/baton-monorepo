docker container exec -it chain-a batond tx ibc-transfer transfer transfer \
                                        channel-0 cosmos1hrpna9v7vs3stzyd4z3xf00676kf78zpe2u5ksvljswn2vnjp3ysawcmtt 100000stake \
                                        --from alice --fees 4000stake --packet-timeout-height 0-0
docker container exec -it chain-a batond --home /go/baton/.chain --keyring-backend test tx ibc-transfer transfer transfer \
                                        channel-0 cosmos1hrpna9v7vs3stzyd4z3xf00676kf78zpe2u5ksvljswn2vnjp3ysawcmtt 100000stake \
                                        --from alice --fees 4000stake --packet-timeout-height 0-0
