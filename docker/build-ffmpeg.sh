#!/bin/sh
# Builds the one pinned FFmpeg both Skein images ship, so they can never drift:
# the fork's commit is the same, only the hardware flags differ.
#   build-ffmpeg.sh generic   FFMPEG_COMMIT
#   build-ffmpeg.sh rockchip  FFMPEG_COMMIT MPP_COMMIT RGA_COMMIT
# The fork (nyanmisaka/ffmpeg-rockchip) publishes no tags, so a commit is the
# only pin that can't move. Output is staged under /opt/ff.
set -eu
variant=$1 ff=$2
stage=/opt/ff

# fetch URL COMMIT DIR: a shallow checkout of one commit.
fetch() {
	git init -q "$3"
	git -C "$3" fetch -q --depth 1 "$1" "$2"
	git -C "$3" checkout -q FETCH_HEAD
}

# stage_libs NAME...: copy installed shared libraries into the stage.
stage_libs() {
	for lib in $(find /usr/lib -name "$1*" -o -name "$2*"); do
		mkdir -p "$stage$(dirname "$lib")"
		cp -a "$lib" "$stage$(dirname "$lib")/"
	done
}

flags="--enable-gpl --enable-version3 --enable-libx264 --enable-libx265 --enable-libsvtav1 --enable-libvmaf --enable-libmp3lame --enable-libzimg --enable-libdav1d --enable-vaapi --enable-chromaprint"
pins="ffmpeg=$ff"

cd /tmp
if [ "$variant" = rockchip ]; then
	mpp=$3 rga=$4
	fetch https://github.com/nyanmisaka/mpp.git "$mpp" mpp
	cmake -S mpp -B mpp/b -DCMAKE_INSTALL_PREFIX=/usr -DCMAKE_BUILD_TYPE=Release \
		-DBUILD_SHARED_LIBS=ON -DBUILD_TEST=OFF
	cmake --build mpp/b -j"$(nproc)"
	cmake --install mpp/b

	fetch https://github.com/nyanmisaka/rk-mirrors.git "$rga" rga
	meson setup rga rga/b --prefix=/usr --libdir=lib --buildtype=release \
		--default-library=shared -Dcpp_args=-fpermissive -Dlibdrm=false -Dlibrga_demo=false
	ninja -C rga/b install

	flags="$flags --enable-libdrm --enable-rkmpp --enable-rkrga"
	pins="$pins\nmpp=$mpp\nrga=$rga"
fi

# libvmaf is not packaged for bookworm. Netflix publishes tags, and the tag
# is the pin. The library installs to /usr/lib and ships in the stage.
fetch https://github.com/Netflix/vmaf.git v3.0.0 vmaf
meson setup vmaf/libvmaf vmaf/b --prefix=/usr --libdir=lib --buildtype=release \
	--default-library=shared -Denable_tests=false -Denable_docs=false
ninja -C vmaf/b install
pins="$pins\nvmaf=v3.0.0"

fetch https://github.com/nyanmisaka/ffmpeg-rockchip.git "$ff" ffmpeg
cd ffmpeg
# shellcheck disable=SC2086
./configure --prefix=/usr --disable-doc $flags
make -j"$(nproc)"
make install DESTDIR="$stage"

stage_libs libvmaf.so libvmaf.so
if [ "$variant" = rockchip ]; then
	stage_libs librockchip_mpp.so librga.so
fi

# Recorded so the admin Transcode tab can show exactly what is installed.
mkdir -p "$stage/etc"
printf "variant=$variant\n$pins\n" > "$stage/etc/skein-ffmpeg-pins"
