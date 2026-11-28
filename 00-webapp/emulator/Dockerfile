# AWS Emulator, built from the Linux package. There is no published image.
#
# It runs natively only on Linux, so on macOS -- which is what most of this team
# develops on -- a container is the only way to run it at all. Running it the same way
# in CI means the local gate and the pipeline gate are the same emulator.
FROM public.ecr.aws/amazonlinux/amazonlinux:2023-minimal

# The package for the build platform. TARGETARCH is amd64 or arm64; the RPM is named
# for the kernel architecture instead, so Apple silicon gets aarch64 and an x86 runner
# gets x86_64. Getting this wrong surfaces as `exec format error` at start.
ARG TARGETARCH
RUN case "$TARGETARCH" in \
      arm64) a=aarch64 ;; \
      amd64) a=x86_64 ;; \
      *) echo "unsupported TARGETARCH: $TARGETARCH" >&2; exit 1 ;; \
    esac \
 && curl -fsSLo /tmp/aws-emulator.rpm \
      "https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/latest/aws-emulator-$a.rpm" \
 && rpm -i /tmp/aws-emulator.rpm \
 && rm -f /tmp/aws-emulator.rpm \
 && mkdir -p /home/emulator \
 && chown 1000 /home/emulator

# Deliberately no version anywhere in that URL. Security fixes and new service coverage
# ship only in the latest package, and a pin here would decide for everyone how much of
# AWS these tests can reach. `make emulator-build` rebuilds with --pull --no-cache.

USER 1000
ENV HOME=/home/emulator
ENV PATH=/opt/aws-emulator/bin:$PATH
EXPOSE 9297

# -b 0.0.0.0 so Docker can forward the port. This is NOT a public bind: compose
# publishes it on the host's loopback only. Everything else is passed as a command.
ENTRYPOINT ["aws-emulator", "-b", "0.0.0.0"]
