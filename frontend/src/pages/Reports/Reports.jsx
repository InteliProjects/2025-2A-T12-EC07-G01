import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from '@clerk/clerk-react';
import { apiClient } from "../../services/api.js";
import Header from "../../components/Header/Header";
import MainCardReports from "../../components/MainCardReports/MainCardReports";
import ReportsList from "../../components/ReportsList/ReportsList";
import "./Reports.css";

export default function Reports() {
  const navigate = useNavigate();
  const { isSignedIn, getToken } = useAuth();
  const [searchTerm, setSearchTerm] = useState("");
  const [selectedMachine, setSelectedMachine] = useState("");
  const [reports, setReports] = useState([]);
  const [machines, setMachines] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!isSignedIn) {
      navigate('/');
    }
  }, [isSignedIn, navigate]);

  useEffect(() => {
    const fetchReports = async () => {
      if (!isSignedIn) return;

      setIsLoading(true);
      try {
        const token = await getToken();
        if (token) {
          apiClient.setAuthToken(token);
        }

        const maintenanceResponse = await apiClient.get('/maintenance_schedules');

        const pumpsResponse = await apiClient.get('/pumps');

        const transformedReports = maintenanceResponse.map(schedule => {
          const pump = pumpsResponse.find(p => p.id === schedule.pump_id);
          const machineName = pump ? `Máquina ${pump.id}` : `Máquina ${schedule.pump_id}`;

          return {
            id: schedule.id,
            name: `Report ${schedule.maintenance_type}`,
            machine: machineName,
            date: new Date(schedule.scheduled_date).toLocaleString('en-US', {
              day: '2-digit',
              month: '2-digit',
              year: 'numeric',
              hour: '2-digit',
              minute: '2-digit'
            }),
            maintenanceType: schedule.maintenance_type,
            status: schedule.status,
            priority: schedule.priority
          };
        });

        setReports(transformedReports);

        const uniqueMachines = [...new Set(transformedReports.map(r => r.machine))];
        setMachines(uniqueMachines);

      } catch (error) {
        console.error('Failed to fetch reports:', error);
        setError('Failed to load reports data');
      } finally {
        setIsLoading(false);
      }
    };

    fetchReports();
  }, [isSignedIn, getToken]);

  const handleSearch = (value) => {
    const v = typeof value === "string" ? value : value?.target?.value ?? "";
    setSearchTerm(v);
  };

  const handleFilter = (machine) => {
    setSelectedMachine(machine);
  };

  const filteredReports = reports.filter((r) => {
    const matchesSearch = r.name.toLowerCase().includes(searchTerm.trim().toLowerCase());
    const matchesMachine = selectedMachine ? r.machine === selectedMachine : true;
    return matchesSearch && matchesMachine;
  });

  if (isLoading) {
    return (
      <div className="page-background">
        <Header />
        <main className="home-content">
          <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>
            <p>Carregando relatórios...</p>
          </div>
        </main>
      </div>
    );
  }

  if (error) {
    return (
      <div className="page-background">
        <Header />
        <main className="home-content">
          <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>
            <p style={{ color: 'red' }}>Erro: {error}</p>
          </div>
        </main>
      </div>
    );
  }

  return (
    <div className="page-background">
      <Header />
      <MainCardReports onSearch={handleSearch} onFilter={handleFilter} machines={machines}>
        <div>
          <section className="section-wrapper">
            <ReportsList reports={filteredReports} />
          </section>
        </div>
      </MainCardReports>
    </div>
  );
};

