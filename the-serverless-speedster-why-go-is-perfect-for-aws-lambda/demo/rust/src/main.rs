use lambda_runtime::{run, service_fn, Error, LambdaEvent};
use serde::{Deserialize, Serialize};
use std::time::Instant;

#[derive(Deserialize)]
struct Request {
    number: Option<i32>,
    iterations: Option<i32>,
    numbers: Option<Vec<i32>>,
}

#[derive(Serialize)]
struct Response {
    results: Vec<i64>,
    sum: i64,
    max: i64,
    min: i64,
    exec_time: String,
    exec_time_ms: i64,
    iterations: i32,
    numbers_input: Vec<i32>,
}

fn fibonacci(n: i32) -> i64 {
    if n <= 1 {
        return n as i64;
    }
    fibonacci(n - 1) + fibonacci(n - 2)
}

async fn function_handler(event: LambdaEvent<Request>) -> Result<Response, Error> {
    let start_time = Instant::now();

    let request = event.payload;
    let iterations = request.iterations.unwrap_or(1);
    let numbers = match request.numbers {
        Some(nums) => nums,
        None => vec![request.number.unwrap_or(25)],
    };

    let mut results = Vec::new();

    for _ in 0..iterations {
        for &num in &numbers {
            if num >= 0 && num <= 40 {
                let result = fibonacci(num);
                results.push(result);
            }
        }
    }

    let duration = start_time.elapsed();
    let exec_time_ms = duration.as_millis() as i64;

    // Calculate statistics
    let mut sum = 0i64;
    let mut max = 0i64;
    let mut min = 0i64;

    if !results.is_empty() {
        min = results[0];
        for &res in &results {
            sum += res;
            if res > max {
                max = res;
            }
            if res < min {
                min = res;
            }
        }
    }

    let response = Response {
        results,
        sum,
        max,
        min,
        exec_time: format!("{}ms", exec_time_ms),
        exec_time_ms,
        iterations,
        numbers_input: numbers,
    };

    Ok(response)
}

#[tokio::main]
async fn main() -> Result<(), Error> {
    tracing_subscriber::fmt()
        .with_max_level(tracing::Level::INFO)
        .with_target(false)
        .without_time()
        .init();

    run(service_fn(function_handler)).await
}

