#!/bin/sh

remove_dangling () {
  echo "Removing dangling containers"
  # docker rmi -f $(docker images -f dangling=true -q)
  docker image prune -f
}

remove_dangling