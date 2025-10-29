import React from "react";
import Header from "../../components/Header/Header";
import RecommendedActions from "../../components/RecommendedActions/RecommendedActions";
import Reports from "../../components/Reports/Reports";
import Summary from "../../components/Summary/Summary";
import MapDashboard from "../../components/MapDashboard/MapDashboard";
import IconButton from "../../components/IconButton/IconButton"; // exemplo de uso
import "./Dashboard.css";

export default function Dashboard() {
	// mocks
	const actions = [
		{ type: "danger", text: "Máquina 325 vai falhar em 30 minutos." },
		{
			type: "warning",
			text: "Componente X da motobomba está fora dos parâmetros.",
		},
		{
			type: "warning",
			text: "Máquina Y diminuiu o indicador X depois de uma crescente.",
		},
	];

	const reports = [
		{ name: "Relatório Máquina X", date: "20/08/2025 10:01" },
		{ name: "Relatório Máquina Y", date: "20/08/2025 09:34" },
		{ name: "Relatório Máquina Z", date: "28/08/2025" },
	];

	const summaryItems = [
		{ value: "XX", label: "Bombas alugadas no momento" },
		{ value: "XX", label: "Bombas alugadas no momento" },
		{ value: "XX", label: "Bombas alugadas no momento" },
	];

	// handlers de exemplo para os botões de ação nos cards
	const handleExpand = (area) => () => {
		console.log("expandir:", area);
		// aqui você pode abrir um modal, navegar, etc.
	};

	return (
		<div className="dashboard">
			<Header />
			<main className="dashboard-content">
				{/* AÇÕES RECOMENDADAS */}
				<section
					className="recommended-actions"
					style={{ position: "relative" }}
				>
					<IconButton
						ariaLabel="Expandir ações recomendadas"
						onClick={handleExpand("acoes")}
						className="card-action"
					>
						⤢
					</IconButton>
					<RecommendedActions actions={actions} />
				</section>

				{/* RESUMO */}
				<section className="summary" style={{ position: "relative" }}>
					<IconButton
						ariaLabel="Expandir resumo"
						onClick={handleExpand("resumo")}
						className="card-action"
					>
						⤢
					</IconButton>
					<Summary items={summaryItems} />
				</section>

				{/* MAPA */}
				<section className="map-dashboard" style={{ position: "relative" }}>
					<IconButton
						ariaLabel="Expandir mapa"
						onClick={handleExpand("mapa")}
						className="card-action"
					>
						⤢
					</IconButton>
					<MapDashboard />
				</section>

				{/* RELATÓRIOS */}
				<section className="reports" style={{ position: "relative" }}>
					<IconButton
						ariaLabel="Expandir relatórios"
						onClick={handleExpand("relatorios")}
						className="card-action"
					>
						⤢
					</IconButton>
					<Reports reports={reports} />
				</section>
			</main>
		</div>
	);
}
