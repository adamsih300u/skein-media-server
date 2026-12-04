#!/bin/sh
# Builds Rockchip MPP, RGA and nyanmisaka's FFmpeg fork at exact commits and
# stages the result under /opt/rk. The fork publishes no tags, so a commit is
# the only pin that can't move. Usage: build-rockchip-ffmpeg.sh MPP RGA FFMPEG
set -eu
mpp=$1 rga=$2 ff=$3
stage=/opt/rk

# fetch URL COMMIT DIR: a shallow checkout of one commit.
fetch() {
	git init -q "$3"
	git -C "$3" fetch -q --depth 1 "$1" "$2"
	git -C "$3" checkout -q FETCH_HEAD
}

cd /tmp
fetch https://github.com/nyanmisaka/mpp.git "$mpp" mpp
cmake -S mpp -B mpp/b -DCMAKE_INSTALL_PREFIX=/usr -DCMAKE_BUILD_TYPE=Release \
	-DBUILD_SHARED_LIBS=ON -DBUILD_TEST=OFF
cmake --build mpp/b -j"$(nproc)"
cmake --install mpp/b

fetch https://github.com/nyanmisaka/rk-mirrors.git "$rga" rga
meson setup rga rga/b --prefix=/usr --libdir=lib --buildtype=release \
	--default-library=shared -Dcpp_args=-fpermissive -Dlibdrm=false -Dlibrga_demo=false
ninja -C rga/b install

fetch https://github.com/nyanmisaka/ffmpeg-rockchip.git "$ff" ffmpeg
cd ffmpeg
./configure --prefix=/usr --disable-doc --enable-gpl --enable-version3 \
	--enable-libdrm --enable-rkmpp --enable-rkrga --enable-libx264 --enable-libzimg
make -j"$(nproc)"
make install DESTDIR="$stage"

# The runtime image needs the MPP and RGA libraries beside ffmpeg.
for lib in $(find /usr/lib -name 'librockchip_mpp.so*' -o -name 'librga.so*'); do
	mkdir -p "$stage$(dirname "$lib")"
	cp -a "$lib" "$stage$(dirname "$lib")/"
done

# Recorded so the admin Transcode tab can show exactly what is installed.
mkdir -p "$stage/etc"
printf 'ffmpeg-rockchip=%s\nmpp=%s\nrga=%s\n' "$ff" "$mpp" "$rga" > "$stage/etc/skein-ffmpeg-pins"
