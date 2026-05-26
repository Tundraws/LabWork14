use pyo3::prelude::*;

#[derive(Debug, Clone, PartialEq)]
pub struct ClimateRecord {
    pub latitude: f64,
    pub longitude: f64,
    pub temperature: f64,
    pub cloud_score: f64,
}

pub fn validate_record(record: &ClimateRecord) -> Result<(), String> {
    if !(-90.0..=90.0).contains(&record.latitude) {
        return Err("latitude must be between -90 and 90".to_string());
    }
    if !(-180.0..=180.0).contains(&record.longitude) {
        return Err("longitude must be between -180 and 180".to_string());
    }
    if !(-90.0..=70.0).contains(&record.temperature) {
        return Err("temperature is outside realistic climate range".to_string());
    }
    if !(0.0..=100.0).contains(&record.cloud_score) {
        return Err("cloud score must be between 0 and 100".to_string());
    }
    Ok(())
}

#[pyfunction]
fn validate_climate_record(
    latitude: f64,
    longitude: f64,
    temperature: f64,
    cloud_score: f64,
) -> PyResult<bool> {
    let record = ClimateRecord {
        latitude,
        longitude,
        temperature,
        cloud_score,
    };
    validate_record(&record).map_err(pyo3::exceptions::PyValueError::new_err)?;
    Ok(true)
}

#[pymodule]
fn climate_validator(module: &Bound<'_, PyModule>) -> PyResult<()> {
    module.add_function(wrap_pyfunction!(validate_climate_record, module)?)?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::{validate_record, ClimateRecord};
    use rstest::rstest;

    #[rstest]
    #[case(0.0, 0.0, 14.0, 50.0)]
    #[case(90.0, 180.0, 70.0, 100.0)]
    #[case(-90.0, -180.0, -90.0, 0.0)]
    fn accepts_boundary_values(
        #[case] latitude: f64,
        #[case] longitude: f64,
        #[case] temperature: f64,
        #[case] cloud_score: f64,
    ) {
        let record = ClimateRecord {
            latitude,
            longitude,
            temperature,
            cloud_score,
        };
        assert!(validate_record(&record).is_ok());
    }

    #[rstest]
    #[case(-91.0, 0.0, 14.0, 50.0)]
    #[case(0.0, 181.0, 14.0, 50.0)]
    #[case(0.0, 0.0, 71.0, 50.0)]
    #[case(0.0, 0.0, 14.0, 101.0)]
    fn rejects_out_of_range_values(
        #[case] latitude: f64,
        #[case] longitude: f64,
        #[case] temperature: f64,
        #[case] cloud_score: f64,
    ) {
        let record = ClimateRecord {
            latitude,
            longitude,
            temperature,
            cloud_score,
        };
        assert!(validate_record(&record).is_err());
    }
}
