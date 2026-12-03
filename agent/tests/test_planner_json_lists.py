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


def _steps():
    return [{"id": "inspect", "description": "Open the portfolio and record holdings", "profile": "computer_use"},
            {"id": "trade", "description": "Sell every GME share", "profile": "computer_use",
             "dependencies": ["inspect"]}]


def test_repair_own_value_followed_by_leaked_parameters():
    # Claude Opus 4.8 via the gateway (MyPCBench, 2026-12-03): the first field holds its own value,
    # then the rest of the call as markup.
    from nemocua_agent.planner import repair_plan_arguments
    leaked = {"requirements": json.dumps(["Sell every GME share"]) + '</parameter>\n<parameter name="steps">'
              + json.dumps(_steps()) + '</parameter>\n</invoke>\n'}
    fields, lost = repair_plan_arguments(leaked)
    assert lost == []
    plan = Plan.model_validate(fields)
    assert [s.id for s in plan.steps] == ["inspect", "trade"] and plan.requirements == ["Sell every GME share"]


def test_repair_own_value_followed_by_closing_tags_only():
    from nemocua_agent.planner import repair_plan_arguments
    fields, lost = repair_plan_arguments({"steps": json.dumps(_steps()) + '</parameter>\n</invoke>\n'})
    assert Plan.model_validate(fields).steps[1].dependencies == ["inspect"]


def test_repair_refuses_unknown_or_duplicate_trailing_fields():
    from nemocua_agent.planner import repair_plan_arguments
    base = json.dumps(["x"]) + '</parameter>\n'
    assert repair_plan_arguments({"requirements": base + '<parameter name="other">1</parameter>'}) is None
    assert repair_plan_arguments({"requirements": base + '<parameter name="requirements">["y"]</parameter>'}) is None


def test_repair_assessment_with_trailing_markup():
    from nemocua_agent.planner import repair_assessment_arguments
    outcome = {"requirement_id": "r1", "status": "satisfied", "reason": "GME sold", "evidence": []}
    leaked = {"conclusion": "Sold all GME and bought VTI.</parameter>\n<parameter name=\"requirements\">"
              + json.dumps([outcome]) + "</parameter>\n</invoke>\n"}
    assessment = Assessment.model_validate(repair_assessment_arguments(leaked))
    assert assessment.conclusion == "Sold all GME and bought VTI." and assessment.requirements[0].status == "satisfied"
    assert repair_assessment_arguments({"conclusion": "ok", "requirements": [outcome]}) is None
    assert repair_assessment_arguments({"conclusion": "x</parameter><parameter name=\"other\">1</parameter>"}) is None
