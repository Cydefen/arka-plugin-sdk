fn main() -> Result<(), Box<dyn std::error::Error>> {
    let protoc = protoc_bin_vendored::protoc_bin_path()?;
    let mut prost = prost_build::Config::new();
    prost.protoc_executable(protoc);
    tonic_build::configure().compile_protos_with_config(
        prost,
        &["../../proto/cydefen/arka/plugin/v1/plugin.proto"],
        &["../../proto"],
    )?;
    println!("cargo:rerun-if-changed=../../proto/cydefen/arka/plugin/v1/plugin.proto");
    Ok(())
}
