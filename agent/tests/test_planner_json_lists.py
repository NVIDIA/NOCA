"""Plans and assessments whose list fields arrive as JSON-encoded strings (seen with Claude Opus 4.8
through the gateway's chat API: every planner retry failed validation and tasks ended invalid_plan)."""
import json

import pytest
from pydantic import ValidationError

from nemocua_agent.planner import Assessment, Plan


def test_plan_accepts_stringified_lists():
    steps = [{"id": "inspect", "description": "Open the portfolio", "profile": "computer_use"},
             {"id": "trade", "description": "Sell GME", "profile": "computer_use", "dependencies": "[\"inspect\"]"}]
    plan = Plan.model_validate({"steps": json.dumps(steps), "requirements": json.dumps(["Sell every GME share"])})
    assert [s.id for s in plan.steps] == ["inspect", "trade"]
    assert plan.steps[1].dependencies == ["inspect"]
    assert plan.requirements == ["Sell every GME share"]


def test_plan_still_rejects_invalid_strings():
    with pytest.raises(ValidationError):
        Plan.model_validate({"steps": "not json", "requirements": []})
    with pytest.raises(ValidationError):
        Plan.model_validate({"steps": json.dumps({"id": "x"}), "requirements": []})  # an object, not a list


def test_assessment_accepts_stringified_requirements():
    outcome = {"requirement_id": "r1", "status": "satisfied", "reason": "done",
               "evidence": json.dumps([{"step_id": "trade", "observation_id": "o1"}])}
    assessment = Assessment.model_validate({"conclusion": "Sold", "requirements": json.dumps([outcome])})
    assert assessment.requirements[0].evidence[0].step_id == "trade"
