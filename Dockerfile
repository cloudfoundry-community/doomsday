FROM golang:1.27.5 AS build

ADD . /go/src/doomsdayproject/doomsday/
RUN cd /go/src/doomsdayproject/doomsday/ \
  && CGO_ENABLED=0 make linux-amd64

FROM ubuntu:18.04
EXPOSE 8111/tcp
COPY --from=build /go/src/doomsdayproject/doomsday/releases/doomsday-linux-amd64 /doomsday/doomsday
ADD ./docker/ /doomsday/
RUN adduser --system --disabled-password --no-create-home --home /doomsday/ doomsday \
  && chown -R doomsday /doomsday && chmod 755 /doomsday/entrypoint.sh
USER doomsday
CMD ["/doomsday/entrypoint.sh"]
