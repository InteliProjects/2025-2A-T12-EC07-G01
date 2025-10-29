import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from '@clerk/clerk-react';
import { apiClient } from "../../services/api.js";
import "./Recommendation.css";
import Header from "../../components/Header/Header";
import MachineCard from "../../components/MachineCard/MachineCard.jsx";
import MainCard from "../../components/MainCard/MainCard.jsx";


const Recommendation = () => {
	const navigate = useNavigate();
	const { isSignedIn, getToken } = useAuth();
	const [searchTerm, setSearchTerm] = useState("");
	const [selectedFilters, setSelectedFilters] = useState([]);
	const [machines, setMachines] = useState([]);
	const [isLoading, setIsLoading] = useState(true);
	const [error, setError] = useState("");

	useEffect(() => {
		if (!isSignedIn) {
			navigate('/');
		}
	}, [isSignedIn, navigate]);

	useEffect(() => {
		const fetchRecommendationData = async () => {
			if (!isSignedIn) return;

			setIsLoading(true);
			try {
				const token = await getToken();
				if (token) {
					apiClient.setAuthToken(token);
				}

				const params = new URLSearchParams();
				if (selectedFilters.length > 0) {
					selectedFilters.forEach(filter => {
						params.append('risk_level', filter);
					});
				}
				if (searchTerm) {
					params.append('search', searchTerm);
				}

				const queryString = params.toString();
				const endpoint = queryString ? `/recommendations?${queryString}` : '/recommendations';

				const response = await apiClient.get(endpoint);

				const transformedMachines = (response.data || []).map(rec => ({
					id: rec.pump_id,
					recommendation: rec,
				}));

				setMachines(transformedMachines);
			} catch (error) {
				console.error('Failed to fetch recommendation data:', error);
				setError('Failed to load recommendation data');
			} finally {
				setIsLoading(false);
			}
		};

		fetchRecommendationData();
	}, [isSignedIn, getToken, selectedFilters, searchTerm]);

	const handleSearch = (value) => {
		setSearchTerm(value);
	};

	const handleFilter = (filters) => {
		setSelectedFilters(filters);
	};

	if (isLoading) {
		return (
			<div>
				<Header />
				<MainCard onSearch={handleSearch} onFilter={handleFilter}>
					<div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>
						<p>Carregando recomendações...</p>
					</div>
				</MainCard>
			</div>
		);
	}

	if (error) {
		return (
			<div>
				<Header />
				<MainCard onSearch={handleSearch} onFilter={handleFilter}>
					<div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>
						<p style={{ color: 'red' }}>Erro: {error}</p>
					</div>
				</MainCard>
			</div>
		);
	}

	return (
		<div>
			<Header />
			<MainCard onSearch={handleSearch} onFilter={handleFilter}>
				<div className="machines-grid">
					{machines.length > 0 ? (
						machines.map((machine) => (
							<MachineCard
								key={machine.id}
								machineNumber={machine.id}
								recommendation={machine.recommendation}
							/>
						))
					) : (
						<div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '200px' }}>
							<p>Nenhuma máquina encontrada para os filtros selecionados.</p>
						</div>
					)}
				</div>
			</MainCard>
		</div>
	);
};

export default Recommendation;
