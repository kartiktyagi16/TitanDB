# TitanDB
A Go key-value database for learning storage and consensus. Follow PROGRESS.md for verified milestones. Requires Go 1.23+ and Make. Use make check for formatting, vet and race tests, make build for the CLI.

## Local cluster
Use make cluster to run three processes and print the first elected leader. In a second terminal run make ui and then bin/console and open http://127.0.0.1:8080. Use Explorer to set a key, isolate the leader under Overview, wait for an election and GET the key. Rejoin that node when done. The local demo enables isolation on purpose. Never expose these ports publicly.
