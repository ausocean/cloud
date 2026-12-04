# Updating oceancenter binaries

1. Create a tag/release of the package in question for tracking purposes
2. Find the MD5 hash of the binary `md5sum <binary>`
3. Gzip the binary `gzip <binary>`
4. Upload the binary to the bucket `gcloud storage cp <binary.gz> gs://oceancenter/dl/share/<binary_name>/<binary_version>/`
5. Create a file named `@latest` containing just `<binary_version>` and upload it to the bucket `gcloud storage cp @latest gs://oceancenter/dl/share/<binary_name>/`
6. Create a new version of the device package by copying the previous release and updating the MD5 hash and version of the binary.
7. Upload the new device package to the bucket `gcloud storage cp pkg.json gs://oceancenter/dl/<device_type>/pkg/<device_package_version>/`
8. Create a file named `@latest` containing just `<device_package_version>` and upload it to the bucket `gcloud storage cp @latest gs://oceancenter/dl/<device_type>/pkg/`