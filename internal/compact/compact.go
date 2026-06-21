package compact

import (
	"context"
	"log"
)

func ManageContext(ctx context.Context, in ManageInput) (ManageOutput, error) {
	out := ManageOutput{BeforeTokens: in.EstimatedToken, AfterTokens: in.EstimatedToken}
	if in.Conv == nil {
		return out, nil
	}
	switch in.Trigger {
	case TriggerManual:
		msgs, before, after, err := ForceCompact(ctx, in)
		out.BeforeTokens, out.AfterTokens = before, after
		if err == nil {
			in.Conv.ReplaceMessages(msgs)
		}
		return out, err
	case TriggerEmergency:
		layer1, _ := OffloadAndSnip(in.Conv.Messages(), in.Replacement, in.Session)
		in.Conv.ReplaceMessages(layer1)
		in.EstimatedToken = EstimateTokens(in.UsageAnchor, layer1, in.AnchorMsgLen)
		msgs, before, after, err := ForceCompact(ctx, in)
		out.BeforeTokens, out.AfterTokens = before, after
		if err == nil {
			in.Conv.ReplaceMessages(msgs)
		}
		return out, err
	default:
		layer1, _ := OffloadAndSnip(in.Conv.Messages(), in.Replacement, in.Session)
		in.Conv.ReplaceMessages(layer1)
		estimated := EstimateTokens(in.UsageAnchor, layer1, in.AnchorMsgLen)
		out.AfterTokens = estimated
		if in.ContextWindow <= SummaryReserve+AutoSafetyMargin {
			log.Printf("compact: context window too small for auto compact: %d", in.ContextWindow)
			return out, nil
		}
		if estimated < int64(in.ContextWindow-SummaryReserve-AutoSafetyMargin) {
			return out, nil
		}
		if in.AutoTracking != nil && in.AutoTracking.Tripped() {
			return out, nil
		}
		in.EstimatedToken = estimated
		msgs, before, after, err := AutoCompact(ctx, in)
		out.BeforeTokens, out.AfterTokens = before, after
		if err == nil {
			in.Conv.ReplaceMessages(msgs)
		}
		return out, err
	}
}
