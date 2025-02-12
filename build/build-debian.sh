#!/bin/bash
set -xe

PACKAGE="SimpleNotificationService"
TMP_DIR="tmp"
VERSION_STRING="$(cat VERSION)"
BINARY_NAME="SimpleNotificationService"
DEB_PACKAGE_DESCRIPTION="SimpleNotificationService"
SERVER_CONFIG_FILE="simple-notification-service-server.yaml"
CONSUMER_CONFIG_FILE="simple-notification-service-consumer.yaml"
SERVER_SYSTEMD_FILE="SimpleNotificationService-Server.service"
CONSUMER_SYSTEMD_FILE="SimpleNotificationService-Consumer.service"

rm -rf ${PACKAGE}-${VERSION_STRING}.deb

mkdir -p $TMP_DIR
mkdir -p "$TMP_DIR/usr/bin"
mkdir -p "$TMP_DIR/etc/ASUS"
mkdir -p "$TMP_DIR/etc/systemd/system"
cp -p "tmp/${PACKAGE}_${VERSION_STRING}" "$TMP_DIR/usr/bin/$BINARY_NAME"
cp -p "etc/$SERVER_CONFIG_FILE" "$TMP_DIR/etc/ASUS/$SERVER_CONFIG_FILE"
cp -p "etc/$CONSUMER_CONFIG_FILE" "$TMP_DIR/etc/ASUS/$CONSUMER_CONFIG_FILE"
cp -p "systemd/$SERVER_SYSTEMD_FILE" "$TMP_DIR/etc/systemd/system/$SERVER_SYSTEMD_FILE"
cp -p "systemd/$CONSUMER_SYSTEMD_FILE" "$TMP_DIR/etc/systemd/system/$CONSUMER_SYSTEMD_FILE"

fpm -t deb \
    -s dir \
    -C $TMP_DIR \
    --name $BINARY_NAME \
    --version $VERSION_STRING \
    --description "$DEB_PACKAGE_DESCRIPTION" \
    -p ${PACKAGE}-${VERSION_STRING}.deb \
    .

mv ${PACKAGE}-${VERSION_STRING}.deb $TMP_DIR/${PACKAGE}-${VERSION_STRING}.deb
rm -rf $TMP_DIR/etc
rm -rf $TMP_DIR/usr