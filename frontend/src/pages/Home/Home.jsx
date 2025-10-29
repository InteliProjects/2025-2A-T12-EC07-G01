import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from '@clerk/clerk-react';
import { apiClient } from "../../services/api.js";
import React from "react";
import Header from "../../components/Header/Header";
import RecommendedActions from "../../components/RecommendedActions/RecommendedActions";
import Reports from "../../components/Reports/Reports";
import Summary from "../../components/Summary/Summary";
import MapDashboard from "../../components/MapDashboard/MapDashboard";
import IconButton from "../../components/IconButton/IconButton";
import "./Home.css";

export default function Home() {
	const navigate = useNavigate();
	const { isSignedIn, getToken } = useAuth();

	const [dashboardData, setDashboardData] = useState({
		summary: [],
		actions: [],
		reports: [],
		sensors: [],
		pumps: []
	});
	const [isLoading, setIsLoading] = useState(true);
	const [error, setError] = useState("");

	useEffect(() => {
		if (!isSignedIn) {
			navigate('/');
		}
	}, [isSignedIn, navigate]);

	useEffect(() => {
		const fetchDashboardData = async () => {
			if (!isSignedIn) return;

			setIsLoading(true);
			try {
				const token = await getToken();
				if (token) {
					apiClient.setAuthToken(token);
				}

				const response = await apiClient.get('/dashboard');

				setDashboardData({
					summary: response.summary || [],
					actions: response.actions || [],
					reports: response.reports || [],
					sensors: response.sensors || [],
					pumps: response.pumps || []
				});
			} catch (error) {
				console.error('Failed to fetch dashboard data:', error);
				setError('Failed to load dashboard data');
			} finally {
				setIsLoading(false);
			}
		};

		fetchDashboardData();
	}, [isSignedIn, getToken]);

	const processedActions = dashboardData.actions;
	const processedReports = dashboardData.reports;
	const summaryItems = dashboardData.summary;

	if (isLoading) {
		return (
			<div className="home">
				<Header />
				<main className="home-content">
					<div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>
						<p>Carregando dados do dashboard...</p>
					</div>
				</main>
			</div>
		);
	}

	if (error) {
		return (
			<div className="home">
				<Header />
				<main className="home-content">
					<div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>
						<p style={{ color: 'red' }}>Erro: {error}</p>
					</div>
				</main>
			</div>
		);
	}

	const handleExpand = (area) => () => {
		navigate(`/${area}`);
  }

	return (
		<div className="home">
			<Header />
			<main className="home-content">
				<div className="home-left-column">
					<section className="section-wrapper">
						<RecommendedActions
							actions={processedActions.length > 0 ? processedActions : [
								{ type: "info", text: "Nenhum alerta recente encontrado." }
							]}
						/>
					</section>

					<section className="section-wrapper">
						<Reports
							reports={processedReports.length > 0 ? processedReports : [
								{ name: "Nenhum relatório disponível", date: "-" }
							]}
						/>
					</section>
				</div>

				<div className="home-right-column">
					<section className="section-wrapper">
						<Summary items={summaryItems} />
					</section>

					<section className="section-wrapper">
            <div className="map-box">
              <IconButton
                ariaLabel="Expandir mapa"
                onClick={handleExpand("map")}
                className="map-button"
				      />
						  <MapDashboard sensors={dashboardData.sensors} pumps={dashboardData.pumps} />
            </div>
					</section>
				</div>
			</main>
		</div>
	);
}