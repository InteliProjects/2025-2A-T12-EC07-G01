import React from "react";
import { useNavigate } from "react-router-dom";
import "./MachineCard.css";

const MachineCard = ({
	machineNumber = 1,
	recommendation = {},
}) => {
    const navigate = useNavigate();

	const parseSpecifications = (spec) => {
		if (!spec) return {};
		try {
			return typeof spec === 'string' ? JSON.parse(spec) : spec;
		} catch {
			return {};
		}
	};

	const specs = parseSpecifications(recommendation.specifications);
	const hasPrediction = recommendation.prediction_id !== null && recommendation.prediction_id !== undefined;

	const machineInfo = [
		{
			label: "Chance de falha",
			value: hasPrediction && recommendation.fail_prob !== null
				? `${(recommendation.fail_prob * 100).toFixed(2)}%`
				: "N/A",
		},
		{
			label: "Modelo",
			value: recommendation.model || "N/A"
		},
		{
			label: "Status",
			value: recommendation.status || "N/A"
		},
		{
			label: "Potência",
			value: specs.power_rating_kw ? `${specs.power_rating_kw} kW` : "N/A"
		},
		{
			label: "Pressão máx.",
			value: specs.max_pressure_bar ? `${specs.max_pressure_bar} bar` : "N/A"
		},
	];

	const getRiskLevelColor = (riskLevel) => {
		switch(riskLevel?.toLowerCase()) {
			case 'critical':
				return '#dc2626';
			case 'high':
				return '#ea580c';
			case 'medium':
				return '#f59e0b';
			case 'low':
				return '#16a34a';
			default:
				return '#6b7280';
		}
	};

	const getRecommendationText = () => {
		if (!hasPrediction) {
			return 'Nenhuma predição disponível para esta bomba.';
		}

		const riskLevel = recommendation.risk_level;
		const failProb = recommendation.fail_prob;

		if (!riskLevel) {
			return 'Predição em processamento. Aguarde para mais informações.';
		}

		const probPercent = failProb ? (failProb * 100).toFixed(1) : 'N/A';

		switch (riskLevel.toLowerCase()) {
			case 'critical':
				return `Risco Critico: Probabilidade de falha de ${probPercent}%.`;
			case 'high':
				return `Risco Alto: Probabilidade de falha de ${probPercent}%.`;
			case 'medium':
				return `Risco Médio: Probabilidade de falha de ${probPercent}%.`;
			case 'low':
				return `Risco Baixo: Probabilidade de falha de ${probPercent}%.`;
			default:
				return `Nível de risco: ${riskLevel}. Probabilidade de falha: ${probPercent}%.`;
		}
	};

	const recommendationText = getRecommendationText();

 		return (
        	<div className="machine-card">
            	<div className="machine-header">
					<div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
						<h2 className="machine-title">
							{recommendation.pump_name || `Bomba ${machineNumber}`}
						</h2>
						{hasPrediction && recommendation.risk_level && (
							<div
								style={{
									width: '12px',
									height: '12px',
									borderRadius: '50%',
									backgroundColor: getRiskLevelColor(recommendation.risk_level)
								}}
								title={`Risco: ${recommendation.risk_level}`}
							/>
						)}
					</div>
               	 	<button
                    	className="expand-button"
                    	onClick={() => navigate('/expanded-machine')}
                	>
                    	<svg width="16" height="16" viewBox="0 0 16 16" fill="none">
                        	<path
                            	d="M6 2L2 2L2 6M10 2L14 2L14 6M14 10L14 14L10 14M6 14L2 14L2 10"
                            	stroke="currentColor"
                            	strokeWidth="1.5"
                            	strokeLinecap="round"
                            	strokeLinejoin="round"
                        	/>
                    	</svg>
                	</button>
			</div>

			<div className="card-content">
				<div className="info-section">
					{machineInfo.map((info, index) => (
						<div key={index} className="info-item">
							<span className="info-label">{info.label}</span>
							<span className="info-value">{info.value}</span>
						</div>
					))}
				</div>
			</div>

			<div className="recommendation-section">
				<h4 className="recommendation-title">Recomendação:</h4>
				<p className="recommendation-text">{recommendationText}</p>
				{hasPrediction && recommendation.prediction_date && (
					<div style={{ marginTop: '10px', fontSize: '11px', color: '#888' }}>
						Última predição: {new Date(recommendation.prediction_date).toLocaleString('pt-BR')}
						{recommendation.risk_level && ` | Nível de risco: ${recommendation.risk_level}`}
					</div>
				)}
			</div>
		</div>
	);
};

export default MachineCard;
