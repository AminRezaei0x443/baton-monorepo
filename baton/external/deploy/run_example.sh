#!/bin/bash
go run main.go launch 6 3 --relayers 1

echo "Waiting 1 minute for docker services to start up..."
sleep 60

docker service list

go run main.go build latency 80
go run main.go build baton
go run main.go serve serve --propose "3s" --propose-delta "500ms" --prevote "1s" --prevote-delta "500ms" --precommit "1s" --precommit-delta "500ms" --commit "5s"

go run main.go calibrate keygen 20
go run main.go calibrate calibrate /home/sldavidson/baton/external/relayer/ --relayers 1
go run main.go calibrate makePeersValidators


go run main.go link recreateTopology pairs_example.txt --router=true
go run main.go rly update
go run main.go rly start
