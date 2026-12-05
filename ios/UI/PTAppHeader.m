#import "PTAppHeader.h"
#import "PTAppIconView.h"
#import "PTAppCell.h"
#import "PTFormat.h"
#import "PTTheme.h"

@implementation PTAppHeader {
    PTAppIconView *_icon;
    UILabel *_name, *_version, *_status;
}

- (instancetype)initWithFrame:(CGRect)frame {
    if ((self = [super initWithFrame:frame])) {
        _icon = [[PTAppIconView alloc] initWithSize:104];
        _name = [PTTheme label:UIFontTextStyleTitle2 weight:UIFontWeightBold color:UIColor.labelColor];
        _version = [PTTheme label:UIFontTextStyleSubheadline weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _status = [PTTheme label:UIFontTextStyleFootnote weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _action = [PTActionButton buttonLarge:YES];
        UIStackView *buttonRow = [[UIStackView alloc] initWithArrangedSubviews:@[_action, [UIView new]]];
        UIStackView *texts = [[UIStackView alloc] initWithArrangedSubviews:@[_name, _version, buttonRow]];
        texts.axis = UILayoutConstraintAxisVertical;
        texts.spacing = 3;
        [texts setCustomSpacing:12 afterView:_version];
        UIStackView *top = [[UIStackView alloc] initWithArrangedSubviews:@[_icon, texts]];
        top.alignment = UIStackViewAlignmentCenter;
        top.spacing = 16;
        UIStackView *col = [[UIStackView alloc] initWithArrangedSubviews:@[top, _status]];
        col.axis = UILayoutConstraintAxisVertical;
        col.spacing = 14;
        col.translatesAutoresizingMaskIntoConstraints = NO;
        [self addSubview:col];
        self.preservesSuperviewLayoutMargins = YES;
        UILayoutGuide *g = self.readableContentGuide;
        [NSLayoutConstraint activateConstraints:@[
            [col.leadingAnchor constraintEqualToAnchor:g.leadingAnchor constant:4],
            [col.trailingAnchor constraintEqualToAnchor:g.trailingAnchor constant:-4],
            [col.topAnchor constraintEqualToAnchor:self.topAnchor constant:12],
            [col.bottomAnchor constraintEqualToAnchor:self.bottomAnchor constant:-4],
        ]];
    }
    return self;
}

- (void)showApp:(PTApp *)app in:(PTCatalog *)catalog {
    DPRelease *r = app.current;
    [_icon showName:r.name icon:app.icon];
    _name.text = r.name;
    _version.text = app.published ? [NSString stringWithFormat:@"Version %@ · %@", PTVersionText(r.version, r.build), PTDateText(app.published)]
                                  : [@"Version " stringByAppendingString:PTVersionText(r.version, r.build)];
    [_action showState:[app stateOn:catalog.device]];
    _status.attributedText = [PTAppCell statusOf:app in:catalog font:_status.font];
}

@end
