import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from '@clerk/clerk-react';
import { apiClient } from "../../services/api.js";
import "./Map.css";
import Header from "../../components/Header/Header";
import MapDashboard from "../../components/MapDashboard/MapDashboard";

export default function Map() {
  const navigate = useNavigate();
  const { isSignedIn, getToken } = useAuth();
  const [pumps, setPumps] = useState([]);
  const [sensors, setSensors] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!isSignedIn) {
      navigate('/');
    }
  }, [isSignedIn, navigate]);

  useEffect(() => {
    const fetchMapData = async () => {
      if (!isSignedIn) return;

      setIsLoading(true);
      try {
        const token = await getToken();
        if (token) {
          apiClient.setAuthToken(token);
        }

        const dashboardResponse = await apiClient.get('/dashboard');

        setPumps(dashboardResponse.pumps || []);
        setSensors(dashboardResponse.sensors || []);
      } catch (error) {
        console.error('Failed to fetch map data:', error);
        setError('Failed to load map data');
      } finally {
        setIsLoading(false);
      }
    };

    fetchMapData();
  }, [isSignedIn, getToken]);

  if (isLoading) {
    return (
      <div className="mapa-expandido-container">
        <Header />
        <div className="mapa-expandido" style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '80vh' }}>
          <p>Carregando mapa...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="mapa-expandido-container">
        <Header />
        <div className="mapa-expandido" style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '80vh' }}>
          <p style={{ color: 'red' }}>Erro: {error}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="mapa-expandido-container">
      <Header />
      <div className="mapa-expandido">
        <MapDashboard pumps={pumps} sensors={sensors} />
      </div>
    </div>
  );
}
