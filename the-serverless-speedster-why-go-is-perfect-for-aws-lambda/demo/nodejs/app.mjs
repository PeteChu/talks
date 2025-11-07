const fibonacci = (n) => {
  if (n <= 1) {
    return n;
  }
  return fibonacci(n - 1) + fibonacci(n - 2);
};

export const lambdaHandler = async (event) => {
  const startTime = performance.now();

  let iterations = event.iterations || 1;
  let numbers = event.numbers || [event.number];

  const results = [];

  for (let i = 0; i < iterations; i++) {
    for (const num of numbers) {
      if (num >= 0 && num <= 40) { // Prevent stack overflow and very long execution
        const result = fibonacci(num);
        results.push(result);
      }
    }
  }

  const endTime = performance.now();
  const execTimeMs = Math.round(endTime - startTime);

  // Calculate statistics
  let sum = 0;
  let max = 0;
  let min = 0;

  if (results.length > 0) {
    min = results[0];
    for (const res of results) {
      sum += res;
      if (res > max) {
        max = res;
      }
      if (res < min) {
        min = res;
      }
    }
  }

  const response = {
    results,
    sum,
    max,
    min,
    exec_time: `${execTimeMs}ms`,
    exec_time_ms: execTimeMs,
    iterations,
    numbers_input: numbers,
  };

  return response;
};
