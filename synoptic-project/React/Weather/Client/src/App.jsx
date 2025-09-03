import { useEffect, useState } from "react";
import "./App.css";

function App() {
  const [weatherData, setWeatherData] = useState(null);
  const [error, setError] = useState(null);

  const getFormattedDate = () => {
    const today = new Date();
    const options = { weekday: "long", month: "long", day: "numeric" };
    return `Today, ${today.toLocaleDateString("en-US", options)}`;
  };

  useEffect(() => {
    // Check if geolocation is available
    if ("geolocation" in navigator) {
      navigator.geolocation.getCurrentPosition(
        async (position) => {
          const { latitude, longitude } = position.coords;

          try {
            // Send location to the API
            const response = await fetch(
              `http://localhost:8080/get-weather?lat=${latitude}&lon=${longitude}`,
              {
                method: "GET",
                headers: {
                  "Content-Type": "application/json",
                },
              }
            );

            if (!response.ok) {
              throw new Error("Failed to fetch weather data");
            }

            const data = await response.json();
            setWeatherData(data);
          } catch (err) {
            setError(err.message);
          }
        },
        (err) => {
          setError("Unable to retrieve location");
        }
      );
    } else {
      setError("Geolocation is not supported by your browser");
    }
  }, []);

  return (
    <main>
      <h1>Weather App</h1>
      {error && <p>Error: {error}</p>}
      {weatherData ? (
        <div class="weather-card">
          <div class="card-header">
            <div class="temperature"> {weatherData.Temperature}</div>
            <div class="date">{getFormattedDate()}</div>
          </div>
          <div class="card-body">
            <div class="weather-info">
              <div class="info-item">
                <div class="info-icon">💧</div>
                <div class="info-label">{weatherData.Humidity}</div>
                <div class="info-value">44%</div>
              </div>
              <div class="info-item">
                <div class="info-icon">🌧️</div>
                <div class="info-label">Rain</div>
                <div class="info-value"> {weatherData.Rain} km/h</div>
              </div>
              <div class="info-item">
                <div class="info-icon">🌡️</div>
                <div class="info-label">Temperature</div>
                <div class="info-value">{weatherData.Temperature}</div>
              </div>
            </div>
            <div class="washing-info">
              <div class="washing-icon">👕</div>
              <div class="washing-label">Washing Forecast</div>
              <div class="washing-value">{weatherData.Washing}</div>
            </div>
          </div>
        </div>
      ) : (
        !error && <p>Loading...</p>
      )}
    </main>
  );
}

export default App;
