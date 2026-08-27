//! Safe building blocks for Arka application-aware backup plugins.

use std::time::{Duration, SystemTime, UNIX_EPOCH};

use thiserror::Error;

pub mod v1 {
    tonic::include_proto!("cydefen.arka.plugin.v1");
}

pub const PROTOCOL_VERSION: &str = "1.0.0";

#[derive(Debug, Error, Eq, PartialEq)]
pub enum ValidationError {
    #[error("invalid plugin lifecycle scope")]
    InvalidScope,
    #[error("plugin lifecycle deadline is invalid")]
    InvalidDeadline,
}

pub fn validate_lifecycle(
    value: &v1::LifecycleContext,
    now: SystemTime,
) -> Result<(), ValidationError> {
    if [
        &value.request_id,
        &value.job_id,
        &value.plugin_instance_id,
        &value.idempotency_key,
    ]
    .iter()
    .any(|value| !valid_identifier(value))
    {
        return Err(ValidationError::InvalidScope);
    }
    let now_millis = now
        .duration_since(UNIX_EPOCH)
        .map_err(|_| ValidationError::InvalidDeadline)?
        .as_millis();
    let deadline =
        u128::try_from(value.deadline_unix_millis).map_err(|_| ValidationError::InvalidDeadline)?;
    if deadline <= now_millis || deadline > now_millis + Duration::from_secs(86_400).as_millis() {
        return Err(ValidationError::InvalidDeadline);
    }
    Ok(())
}

fn valid_identifier(value: &str) -> bool {
    !value.is_empty()
        && value.len() <= 255
        && value
            .bytes()
            .all(|byte| byte.is_ascii_alphanumeric() || matches!(byte, b'.' | b'_' | b'-'))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn lifecycle_is_instance_scoped() {
        let now = UNIX_EPOCH + Duration::from_secs(1_800_000_000);
        let lifecycle = v1::LifecycleContext {
            request_id: "request-1".into(),
            job_id: "job-1".into(),
            plugin_instance_id: "postgres-primary".into(),
            idempotency_key: "attempt-1".into(),
            deadline_unix_millis: 1_800_000_060_000,
        };
        assert_eq!(validate_lifecycle(&lifecycle, now), Ok(()));
    }
}
